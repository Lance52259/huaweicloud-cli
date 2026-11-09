# ShowDetailOfDictionary



- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/dictionaries/{{dict_code}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dict_code
    required    string    path    Data dictionary code.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud ROMA ShowDetailOfDictionary --cli-profile=profileName --project_id=value --dict_code=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dict_catalog
    string    -
  dict_code
    string    -
  dict_data
    string    -
  dict_extend_one
    string    -
  dict_extend_two
    string    -
  dict_name
    string    -
  dict_parent_code
    string    -
  create_time
    string    -
  dict_type
    string    -
  update_time
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2020-09-19T07:27:47Z",
  "dict_catalog": "vpc_channel",
  "dict_code": "test",
  "dict_extend_one": "",
  "dict_extend_two": "",
  "dict_name": "dict_demo",
  "dict_parent_code": "",
  "dict_type": "user",
  "update_time": "2020-09-19T07:27:47Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3093",
  "error_msg": "App quota c900c5612dbe451bb43cbcc49cfaf2f3 does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
