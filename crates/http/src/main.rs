//! Servicio HTTP del cálculo. Sin estado: recibe un viaje y devuelve sus
//! emisiones. Lo usa la API de Go, que no recalcula nada (AGENTS.md, regla 1).
//!
//! `POST /v1/calculate` con el mismo JSON del paquete de Python y del
//! simulador. Si `ENGINE_TOKEN` está definido, exige `Authorization: Bearer`.

use std::net::SocketAddr;
use std::time::Duration;

use axum::Router;
use axum::body::Bytes;
use axum::extract::{Request, State};
use axum::http::{HeaderValue, StatusCode, header};
use axum::middleware::{self, Next};
use axum::response::{IntoResponse, Response};
use axum::routing::{get, post};
use subtle::ConstantTimeEq;
use tower::ServiceBuilder;
use tower::limit::ConcurrencyLimitLayer;
use tower_http::limit::RequestBodyLimitLayer;
use tower_http::set_header::SetResponseHeaderLayer;
use tower_http::timeout::TimeoutLayer;

/// Un viaje con mil envíos cabe de sobra.
const MAX_BODY: usize = 256 * 1024;
const TIMEOUT: Duration = Duration::from_secs(5);
const MAX_IN_FLIGHT: usize = 64;

#[derive(Clone, Default)]
struct Config {
    token: Option<String>,
}

fn error(status: StatusCode, message: &str) -> Response {
    let body = serde_json::json!({ "error": message }).to_string();
    (status, [(header::CONTENT_TYPE, "application/json")], body).into_response()
}

async fn require_token(State(config): State<Config>, req: Request, next: Next) -> Response {
    if let Some(expected) = &config.token {
        let given = req
            .headers()
            .get(header::AUTHORIZATION)
            .and_then(|v| v.to_str().ok())
            .and_then(|v| v.strip_prefix("Bearer "))
            .unwrap_or_default();
        if !bool::from(given.as_bytes().ct_eq(expected.as_bytes())) {
            return error(StatusCode::UNAUTHORIZED, "token inválido");
        }
    }
    next.run(req).await
}

async fn calculate(body: Bytes) -> Response {
    let Ok(text) = std::str::from_utf8(&body) else {
        return error(StatusCode::BAD_REQUEST, "el cuerpo no es UTF-8");
    };
    match huella_json::calculate(text) {
        Ok(out) => ([(header::CONTENT_TYPE, "application/json")], out).into_response(),
        Err(e) => error(StatusCode::BAD_REQUEST, &e),
    }
}

fn router(config: Config) -> Router {
    let v1 = Router::new()
        .route("/v1/calculate", post(calculate))
        .route_layer(middleware::from_fn_with_state(config.clone(), require_token));
    Router::new()
        .route("/healthz", get(|| async { "ok" }))
        .merge(v1)
        .fallback(|| async { error(StatusCode::NOT_FOUND, "ruta inexistente") })
        .layer(
            ServiceBuilder::new()
                .layer(TimeoutLayer::with_status_code(StatusCode::SERVICE_UNAVAILABLE, TIMEOUT))
                .layer(ConcurrencyLimitLayer::new(MAX_IN_FLIGHT))
                .layer(RequestBodyLimitLayer::new(MAX_BODY))
                .layer(SetResponseHeaderLayer::overriding(
                    header::X_CONTENT_TYPE_OPTIONS,
                    HeaderValue::from_static("nosniff"),
                ))
                .layer(SetResponseHeaderLayer::overriding(
                    header::CACHE_CONTROL,
                    HeaderValue::from_static("no-store"),
                )),
        )
        .with_state(config)
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let token = std::env::var("ENGINE_TOKEN").ok().filter(|t| !t.is_empty());
    if let Some(t) = &token {
        if t.len() < 32 {
            return Err("ENGINE_TOKEN debe tener al menos 32 caracteres".into());
        }
    }
    let port: u16 = std::env::var("PORT").ok().and_then(|p| p.parse().ok()).unwrap_or(8082);
    let addr = SocketAddr::from(([0, 0, 0, 0], port));
    let listener = tokio::net::TcpListener::bind(addr).await?;
    eprintln!("huella-http escuchando en {addr} (token: {})", token.is_some());
    axum::serve(listener, router(Config { token }))
        .with_graceful_shutdown(async {
            let _ = tokio::signal::ctrl_c().await;
        })
        .await?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use axum::body::Body;
    use http_body_util::BodyExt;
    use tower::ServiceExt;

    const TRIP: &str = r#"{"shipments":[{"id":"a","mass_kg":1000,"distance_km":100},{"id":"b","mass_kg":1000,"distance_km":200}],
        "fuel":{"fuel":"diesel","unit":"litre","used":30,"ttw_kg_per_unit":2.7,"wtt_kg_per_unit":0.7,"source":"muestra","version":"prueba"}}"#;

    async fn call(config: Config, token: Option<&str>, body: &str) -> (StatusCode, serde_json::Value) {
        let mut req = Request::post("/v1/calculate").header(header::CONTENT_TYPE, "application/json");
        if let Some(t) = token {
            req = req.header(header::AUTHORIZATION, format!("Bearer {t}"));
        }
        let res = router(config)
            .oneshot(req.body(Body::from(body.to_owned())).unwrap())
            .await
            .unwrap();
        let status = res.status();
        let bytes = res.into_body().collect().await.unwrap().to_bytes();
        (status, serde_json::from_slice(&bytes).unwrap_or_default())
    }

    #[tokio::test]
    async fn calculates_with_the_shared_library() {
        let (status, out) = call(Config::default(), None, TRIP).await;
        assert_eq!(status, StatusCode::OK);
        assert_eq!(out["wtw_g"], 102_000);
        assert_eq!(out["allocations"][1]["wtw_g"], 68_000);
        assert_eq!(out["sample"], true);
    }

    #[tokio::test]
    async fn requires_the_token_when_configured() {
        let config = Config {
            token: Some("t".repeat(32)),
        };
        assert_eq!(call(config.clone(), None, TRIP).await.0, StatusCode::UNAUTHORIZED);
        assert_eq!(
            call(config.clone(), Some("otro"), TRIP).await.0,
            StatusCode::UNAUTHORIZED
        );
        assert_eq!(call(config, Some(&"t".repeat(32)), TRIP).await.0, StatusCode::OK);
    }

    #[tokio::test]
    async fn bad_input_is_a_readable_400() {
        let (status, out) = call(Config::default(), None, r#"{"shipments": []}"#).await;
        assert_eq!(status, StatusCode::BAD_REQUEST);
        assert_eq!(out["error"], "pasa exactamente una base: fuel o intensity");
        let big = "x".repeat(MAX_BODY + 1);
        assert_eq!(
            call(Config::default(), None, &big).await.0,
            StatusCode::PAYLOAD_TOO_LARGE
        );
    }
}
