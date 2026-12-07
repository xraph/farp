import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, it, expect } from 'vitest';
import {
  calculateRoutesChecksum,
  createManifest,
  validateManifest,
  ValidationError,
} from '../src/index';
import type { RouteDescriptor, SchemaManifest } from '../src/index';

const FIVE_GIB = 5 * 1024 * 1024 * 1024;

interface Vector {
  name: string;
  manifest: SchemaManifest;
  routes_checksum: string;
}

// Shared with the Go and Rust tests: agreeing on these vectors means the
// three implementations hash a manifest to the same bytes.
const vectors: Vector[] = JSON.parse(
  readFileSync(
    fileURLToPath(new URL('../../testdata/routes_checksum_vectors.json', import.meta.url)),
    'utf8',
  ),
).vectors;

function manifestWith(routes: RouteDescriptor[]): SchemaManifest {
  const manifest = createManifest('svc', 'v1.0.0', 'instance-1');
  manifest.endpoints.health = '/health';
  manifest.route_table = routes;
  return manifest;
}

describe('route limits', () => {
  describe('routes checksum golden vectors', () => {
    it('has vectors', () => {
      expect(vectors.length).toBeGreaterThan(0);
    });

    for (const vector of vectors) {
      it(vector.name, async () => {
        expect(await calculateRoutesChecksum(vector.manifest)).toBe(vector.routes_checksum);
      });
    }
  });

  describe('calculateRoutesChecksum', () => {
    const upload = (): RouteDescriptor[] => [
      { path: '/upload', methods: ['POST'], protocol: 'rest' },
      { path: '/upload', methods: ['GET'], protocol: 'rest' },
    ];

    it('changes when max_body_size changes', async () => {
      const routes = upload();
      const base = await calculateRoutesChecksum(manifestWith(routes));
      routes[0].max_body_size = FIVE_GIB;
      expect(await calculateRoutesChecksum(manifestWith(routes))).not.toBe(base);
    });

    it('changes when timeout changes', async () => {
      const routes = upload();
      const base = await calculateRoutesChecksum(manifestWith(routes));
      routes[0].timeout = '2h';
      expect(await calculateRoutesChecksum(manifestWith(routes))).not.toBe(base);
    });

    it('treats zero and empty limits as unset', async () => {
      const routes = upload();
      const base = await calculateRoutesChecksum(manifestWith(routes));
      routes[0].max_body_size = 0;
      routes[0].timeout = '';
      expect(await calculateRoutesChecksum(manifestWith(routes))).toBe(base);
    });

    it('ignores the input order of routes sharing a path', async () => {
      const routes = upload();
      const base = await calculateRoutesChecksum(manifestWith(routes));
      expect(await calculateRoutesChecksum(manifestWith(routes.reverse()))).toBe(base);
    });
  });

  describe('validateManifest', () => {
    it('accepts a positive max_body_size', async () => {
      await expect(
        validateManifest(
          manifestWith([
            { path: '/upload', methods: ['POST'], protocol: 'rest', max_body_size: FIVE_GIB },
          ]),
        ),
      ).resolves.toBeUndefined();
    });

    it.each([-1, 1.5])('rejects max_body_size %s', async (size) => {
      const err = await validateManifest(
        manifestWith([{ path: '/upload', methods: ['POST'], protocol: 'rest', max_body_size: size }]),
      ).catch((e: unknown) => e);
      expect(err).toBeInstanceOf(ValidationError);
      expect((err as ValidationError).field).toBe('route_table[0].max_body_size');
    });
  });
});
