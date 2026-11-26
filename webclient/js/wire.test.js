// Wire format decode timing (bead greyvar-lxm). Needs frames written by
// the server's TestWireSizes: GREYVAR_WIRE_FIXTURES=<dir> on both runs.
import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { fromBinary } from '@bufbuild/protobuf'
import { ServerUpdateSchema } from './gen/server_to_client_messages_pb.js'
import { buildGridFromMessage } from './gridFromMessage.js'

const dir = process.env.GREYVAR_WIRE_FIXTURES

function mean (n, fn) {
  fn()
  const start = performance.now()
  for (let i = 0; i < n; i++) fn()
  return (performance.now() - start) / n
}

describe.skipIf(!dir)('wire decode', () => {
  for (const name of ['join', 'seam']) {
    it(`${name} frame: JSON.parse vs protobuf fromBinary`, () => {
      const text = readFileSync(join(dir, `${name}.json`), 'utf8')
      const bin = new Uint8Array(readFileSync(join(dir, `${name}.pb`)))
      const parse = mean(20, () => JSON.parse(text))
      const decode = mean(20, () => fromBinary(ServerUpdateSchema, bin))
      const gridJson = mean(20, () => buildGridFromMessage(JSON.parse(text).grid))
      const gridPb = mean(20, () => buildGridFromMessage(fromBinary(ServerUpdateSchema, bin).grid))
      console.log(`${name}: JSON.parse ${parse.toFixed(2)} ms, fromBinary ${decode.toFixed(2)} ms; ` +
        `with buildGridFromMessage: json ${gridJson.toFixed(2)} ms, pb ${gridPb.toFixed(2)} ms`)
      expect(fromBinary(ServerUpdateSchema, bin).grid?.gridId).toBe(JSON.parse(text).grid?.gridId)
    })
  }
})
