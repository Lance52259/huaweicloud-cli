# ListSecuritySecrecyLevels

This API is used to obtain a security level.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/data-classification/secrecy-level`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --desc
    optional    boolean    query    Sorting rule
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    Sorting field. The value can be **createdAt**, **createdBy**, **updatedAt**, **updatedBy**, **name**, or **description**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecuritySecrecyLevels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecuritySecrecyLevels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desc": true,
    "limit": 1,
    "offset": 1,
    "order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecuritySecrecyLevels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of security levels
  content.[N].secrecy_level_id
    string    Security level ID
  content.[N].secrecy_level_name
    string    Security level name
  content.[N].secrecy_level_number
    integer    Security level No.
  content.[N].description
    string    Security level description
  content.[N].created_by
    string    Creator
  content.[N].created_at
    integer    Creation time
  content.[N].updated_by
    string    Updater
  content.[N].updated_at
    integer    Update time
  content.[N].instance_id
    string    DataArts Studio instance ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": [
    {
      "created_at": 1668998595733,
      "created_by": "ei_dayu_xxxxxx_01",
      "description": "test secrecy level",
      "instance_id": "ff1b509366614b23a51866233c696501",
      "secrecy_level_id": "8a948095841c87e90184980d01a20000",
      "secrecy_level_name": "test_secrecy_level",
      "secrecy_level_number": 1,
      "updated_at": 1709558070704,
      "updated_by": "ei_dayu_xxxxxx_01"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
