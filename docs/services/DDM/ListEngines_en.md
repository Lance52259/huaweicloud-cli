# ListEngines

This API is used to query information about DDM engine.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v2/{{project_id}}/engines`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 128. The default value is 128.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

```bash
hcloud DDM ListEngines --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  engineGroups.[N].id
    string    Engine ID.
  engineGroups.[N].name
    string    Engine name.
  engineGroups.[N].supportAzs.[N].code
    string    AZ code.
  engineGroups.[N].supportAzs.[N].favored
    boolean    Whether the current AZ is supported.
  engineGroups.[N].supportAzs.[N].name
    string    AZ name.
  engineGroups.[N].version
    string    Engine version.
  limit
    integer    Number of records displayed on each page.
  offset
    integer    Which page the server starts returning items.
  total
    integer    Total records returned by querying DDM engine information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "engineGroups": [
    {
      "id": "b6907aa2-aacb-3ac9-9782-b90b152d456c",
      "name": "ddm",
      "supportAzs": [
        {
          "code": "az1xahz",
          "favored": false,
          "name": "az1xahz"
        },
        {
          "code": "az2xahz",
          "favored": true,
          "name": "az2xahz"
        }
      ],
      "version": "3.0.8"
    }
  ],
  "limit": 128,
  "offset": 0,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
