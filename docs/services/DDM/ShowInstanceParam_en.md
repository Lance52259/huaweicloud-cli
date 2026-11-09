# ShowInstanceParam

This API is used to query parameters of a specified DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default language is Chinese. zh-cn indicates the language is Chinese. en-us indicates the language is English.
  --instance_id
    required    string    path    DDM instance ID.
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 128. The default value is 128.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ShowInstanceParam --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ShowInstanceParam --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ShowInstanceParam --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configuration_parameter.[N].data_type
    string    Parameter type.
  configuration_parameter.[N].description
    string    Parameter description.
  configuration_parameter.[N].name
    string    Parameter name.
  configuration_parameter.[N].need_restart
    string    Whether the instance needs to be restarted.
  configuration_parameter.[N].read_only
    string    Whether the parameter is read-only.
  configuration_parameter.[N].value
    string    Parameter value.
  configuration_parameter.[N].value_range
    string    Parameter value range.
  description
    string    Parameter group description.
  id
    string    Parameter group ID.
  limit
    integer    Number of records displayed on each page.
  name
    string    Parameter group name.
  offset
    integer    Which page the server starts returning items.
  total
    integer    Total collections.
  updated
    string    Time when DDM instance parameters are last updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration_parameter": [
    {
      "data_type": "integer",
      "description": "Maximum size of the temporary table.",
      "name": "temp_table_size_limit",
      "need_restart": "0",
      "read_only": "0",
      "value": "1000000",
      "value_range": "500000-2000000000"
    }
  ],
  "description": "ParamGroup for instance",
  "id": "08142a7de30d40549f04fe4757c6660cpr09",
  "limit": "128",
  "name": "ddm_69873de2-072",
  "offset": "0",
  "total": 22,
  "updated": "2021-11-09 03:26:52"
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
