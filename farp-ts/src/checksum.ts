import type { SchemaManifest, PathRewrite } from './types.js';

/**
 * Computes a SHA-256 hex digest of the given string using the Web Crypto API.
 */
async function sha256(data: string): Promise<string> {
  const encoder = new TextEncoder();
  const buffer = encoder.encode(data);
  const hashBuffer = await crypto.subtle.digest('SHA-256', buffer);
  const hashArray = new Uint8Array(hashBuffer);
  return Array.from(hashArray)
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
}

/**
 * Calculates the SHA256 checksum of a schema by JSON-serializing it first.
 */
export async function calculateSchemaChecksum(schema: unknown): Promise<string> {
  const data = JSON.stringify(schema);
  return sha256(data);
}

/**
 * Calculates the SHA256 checksum of a manifest by combining all schema hashes
 * in a deterministic order (sorted by schema type).
 */
export async function calculateManifestChecksum(manifest: SchemaManifest): Promise<string> {
  if (manifest.schemas.length === 0) {
    return '';
  }

  // Sort schemas by type for deterministic hashing
  const sorted = [...manifest.schemas].sort((a, b) => {
    if (a.type < b.type) return -1;
    if (a.type > b.type) return 1;
    return 0;
  });

  // Concatenate all schema hashes
  const combined = sorted.map((s) => s.hash).join('');

  return sha256(combined);
}

/**
 * Calculates a SHA256 hash of the route-affecting fields.
 * Covers: routing config (strategy, base_path, subdomain, rewrite, strip_prefix)
 * and sorted route table entries (path + methods + protocol + per-route limits).
 * This hash is used by gateways to detect whether route remounting is needed.
 *
 * The canonical form (spec §12.3) must stay byte-identical to the Go and Rust
 * implementations: key order and which keys are omitted are part of the hash.
 */
export async function calculateRoutesChecksum(manifest: SchemaManifest): Promise<string> {
  interface RouteEntry {
    path: string;
    methods?: string[];
    protocol: string;
    timeout?: string;
    max_body_size?: number;
  }

  interface RouteCanonical {
    strategy: string;
    base_path: string;
    subdomain: string;
    rewrite: PathRewrite[];
    strip_prefix: boolean;
    routes: RouteEntry[];
    health: string;
    graphql: string;
    openapi: string;
    asyncapi: string;
  }

  const routeTable = manifest.route_table ?? [];

  const cmp = (a: string, b: string): number => (a < b ? -1 : a > b ? 1 : 0);

  // Empty values become undefined so JSON.stringify drops the key, the way
  // Go's omitempty does.
  const sortedRoutes: RouteEntry[] = routeTable
    .map((r) => ({
      path: r.path,
      methods: r.methods && r.methods.length > 0 ? [...r.methods].sort() : undefined,
      protocol: r.protocol,
      timeout: r.timeout ? r.timeout : undefined,
      max_body_size: r.max_body_size ? r.max_body_size : undefined,
    }))
    // Order on every hashed field so routes sharing a path (one descriptor
    // per method) hash in the same order in every implementation.
    .sort(
      (a, b) =>
        cmp(a.path, b.path) ||
        cmp(a.protocol, b.protocol) ||
        cmp((a.methods ?? []).join(','), (b.methods ?? []).join(',')) ||
        cmp(a.timeout ?? '', b.timeout ?? '') ||
        (a.max_body_size ?? 0) - (b.max_body_size ?? 0),
    );

  const canonical: RouteCanonical = {
    strategy: manifest.routing.strategy ?? '',
    base_path: manifest.routing.base_path ?? '',
    subdomain: manifest.routing.subdomain ?? '',
    rewrite: manifest.routing.rewrite ?? [],
    strip_prefix: manifest.routing.strip_prefix ?? false,
    routes: sortedRoutes,
    health: manifest.endpoints.health ?? '',
    graphql: manifest.endpoints.graphql ?? '',
    openapi: manifest.endpoints.openapi ?? '',
    asyncapi: manifest.endpoints.asyncapi ?? '',
  };

  const data = JSON.stringify(canonical);
  return sha256(data);
}
