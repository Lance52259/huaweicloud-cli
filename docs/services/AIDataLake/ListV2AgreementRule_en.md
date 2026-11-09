# ListV2AgreementRule

Query the system built-in tenant agreement content list. Users can learn about agreement names, versions, etc. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/agreement/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud AIDataLake ListV2AgreementRule --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agreement_rules.[N].agreement_name
    string    **Parameter Description**: Agreement name.
    **Value Range**: Length is 1-128 characters, combination of English letters, numbers, underscores and hyphens.
  agreement_rules.[N].display_name
    string    **Parameter Description**: Agreement display name.
    **Value Range**: Length does not exceed 512 characters.
  agreement_rules.[N].version
    string    **Parameter Description**: Agreement version.
    **Value Range**: Length is 1~128 characters.
  agreement_rules.[N].url
    string    **Parameter Description**: Agreement link.
    **Value Range**: Length does not exceed 2000 characters.
  total
    integer    **Parameter Description**: System agreement total count.
    **Value Range**: 0~1000。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agreement_rules": [
    {
      "agreement_name": "service_name",
      "display_name": "service name",
      "url": "https://service/v1",
      "version": "v1"
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Enter correct resource and project IDs."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
