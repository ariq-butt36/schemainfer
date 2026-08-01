# schemainfer

Infer a JSON Schema draft from JSONL records captured from an RPC endpoint.

```
go run . samples.jsonl --out schema.json
```

Two sample records:

```
{"id":1,"method":"eth_call","params":[]}
{"id":2,"method":"eth_blockNumber"}
```

The generated schema:

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "required": ["id", "method"],
  "properties": {
    "id": {"type": "number"},
    "method": {"type": "string"},
    "params": {"type": "array", "items": {"type": "object"}}
  }
}
```

## How it works

Every non-empty line is decoded into a generic value. The inferrer groups the
samples by node, unions the observed JSON types, and recurses into objects and
array items. Field names are sorted so repeated runs stay reproducible.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--out` | stdout | destination for the schema |
| `--title` | empty | `title` annotation |
| `--draft` | 2020-12 | `$schema` URI |
| `--max-depth` | 8 | nesting cap |
| `--required-threshold` | 0.9 | share of records that must contain a key |

## Behaviour notes

- A key becomes `required` only when it appears in at least the threshold
  fraction of object samples.
- Mixed scalar types produce a schema without a `type` keyword rather than a
  guessed union.
- Empty input yields an empty schema; the exit code is still zero.

## Development

```
git clone https://github.com/ariq-butt36/schemainfer
go test ./...
go vet ./...
```

## Limitations

Inference is structural only. Formats, ranges, and `additionalProperties`
constraints are not derived from the data.

## License

MIT
