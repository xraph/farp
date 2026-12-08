//! Per-route limits on `RouteDescriptor` and the routes checksum canonical form.

use farp::manifest::calculate_routes_checksum;
use farp::types::{RouteDescriptor, SchemaManifest};

const FIVE_GIB: i64 = 5 << 30;

fn route(path: &str, method: &str) -> RouteDescriptor {
    RouteDescriptor {
        path: path.to_string(),
        methods: vec![method.to_string()],
        protocol: "rest".to_string(),
        ..Default::default()
    }
}

#[test]
fn max_body_size_is_serialized_only_when_set() {
    let mut upload = route("/upload", "POST");
    upload.max_body_size = FIVE_GIB;
    let json = serde_json::to_value(&upload).unwrap();
    assert_eq!(json["max_body_size"], serde_json::json!(FIVE_GIB));

    let plain = serde_json::to_value(route("/users", "GET")).unwrap();
    assert!(plain.get("max_body_size").is_none(), "{plain}");
}

#[test]
fn route_without_max_body_size_decodes_to_zero() {
    let decoded: RouteDescriptor =
        serde_json::from_str(r#"{"path":"/users","methods":["GET"],"protocol":"rest"}"#).unwrap();
    assert_eq!(decoded.max_body_size, 0);

    let decoded: RouteDescriptor = serde_json::from_str(
        r#"{"path":"/upload","protocol":"rest","timeout":"2h","max_body_size":5368709120}"#,
    )
    .unwrap();
    assert_eq!(decoded.max_body_size, FIVE_GIB);
    assert_eq!(decoded.timeout.as_deref(), Some("2h"));
}

#[test]
fn validate_rejects_negative_max_body_size() {
    let mut manifest = farp::manifest::new_manifest("svc", "v1.0.0", "instance-1");
    manifest.endpoints.health = "/health".to_string();

    let mut upload = route("/upload", "POST");
    upload.max_body_size = FIVE_GIB;
    manifest.route_table = vec![upload];
    manifest.validate().unwrap();

    manifest.route_table[0].max_body_size = -1;
    let err = manifest.validate().unwrap_err().to_string();
    assert!(err.contains("route_table[0].max_body_size"), "{err}");
}

// Shared with the Go and TypeScript tests: agreeing on these vectors means the
// three implementations hash a manifest to the same bytes.
#[test]
fn routes_checksum_matches_golden_vectors() {
    let path = concat!(
        env!("CARGO_MANIFEST_DIR"),
        "/../testdata/routes_checksum_vectors.json"
    );
    let raw = std::fs::read_to_string(path).expect("read routes checksum vectors");
    let file: serde_json::Value = serde_json::from_str(&raw).unwrap();
    let vectors = file["vectors"].as_array().unwrap();
    assert!(!vectors.is_empty());

    for vector in vectors {
        let name = vector["name"].as_str().unwrap();
        let manifest: SchemaManifest = serde_json::from_value(vector["manifest"].clone()).unwrap();
        let got = calculate_routes_checksum(&manifest).unwrap();
        assert_eq!(
            got,
            vector["routes_checksum"].as_str().unwrap(),
            "vector {name:?}"
        );
    }
}

#[test]
fn routes_checksum_tracks_limits_and_ignores_tie_order() {
    let mut manifest = farp::manifest::new_manifest("svc", "v1.0.0", "instance-1");
    manifest.endpoints.health = "/health".to_string();
    manifest.route_table = vec![route("/upload", "POST"), route("/upload", "GET")];
    let base = calculate_routes_checksum(&manifest).unwrap();

    manifest.route_table.swap(0, 1);
    assert_eq!(calculate_routes_checksum(&manifest).unwrap(), base);

    manifest.route_table[0].timeout = Some(String::new());
    assert_eq!(
        calculate_routes_checksum(&manifest).unwrap(),
        base,
        "an empty timeout hashes as unset"
    );

    manifest.route_table[0].max_body_size = FIVE_GIB;
    let with_limit = calculate_routes_checksum(&manifest).unwrap();
    assert_ne!(with_limit, base);

    manifest.route_table[0].timeout = Some("2h".to_string());
    assert_ne!(calculate_routes_checksum(&manifest).unwrap(), with_limit);
}
