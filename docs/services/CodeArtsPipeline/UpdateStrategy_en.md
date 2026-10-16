# UpdateStrategy

Update Strategy

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `PUT /v2/{{domain_id}}/tenant/rule-sets/{{rule_set_id}}/update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Tenant ID
  --rule_set_id
    required    string    path    Rule Set ID
  --name
    required    string    body    **Definition:**
    Policy name.
    **Constraints**:
    The policy name can contain only letters, digits, hyphens (-), and underscores (_).
    **Value range**:
    Enter a maximum of 128 characters.
    **Default value**:
    N/A
  --rules.[N].id
    optional    string    body    **Definition**:
    Rule ID, which is the unique identifier of a rule. Obtain the rule ID by calling the API for [obtaining rules by page](ListRule.xml). **data.id** indicates the rule ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --rules.[N].is_valid
    optional    boolean    body    **Definition:**
    Rule status.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: enabled.
    - **false**: disabled.
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsPipeline UpdateStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline UpdateStrategy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "name": "value",
    "rules": [
      {
        "id": "value",
        "is_valid": true
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "rule_set_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline UpdateStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
