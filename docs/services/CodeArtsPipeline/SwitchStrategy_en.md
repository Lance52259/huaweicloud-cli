# SwitchStrategy

Switch Strategy

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `PUT /v2/{{domain_id}}/tenant/rule-sets/{{rule_set_id}}/switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --rule_set_id
    required    string    path    Rule Set ID
  --is_valid
    required    boolean    body    **Definition:**
    Rule template instance status.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: enabled.
    - **false**: disabled.
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CodeArtsPipeline SwitchStrategy --cli-profile=profileName --domain_id=value --rule_set_id=value --is_valid=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rule_set_id": "6cb18ee5ca1c48caa335706e0e5ee288",
  "status": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
