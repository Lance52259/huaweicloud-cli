# ListModels

Query the list of resource models.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/access-cfg/v3.1/resource/models`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --display_name
    optional    string    query    Resource type name.
  --expect_fields
    optional    boolean    query    Return attribute list:name,display_name,service_id and description
  --limit
    optional    integer    query    Indicates the maximum number of records that can be returned.
  --name
    optional    string    query    Resource type
  --query_type
    optional    string    query    Query Type, The options are best and multiple.
  --region_id
    optional    string    query    Region ID.
  --service_id
    optional    string    query    Service id.
  --start
    optional    integer    query    Indicates the start position of a pagination query. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListModels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListModels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "display_name": "value",
    "expect_fields": true,
    "limit": 1,
    "name": "value",
    "query_type": "value",
    "region_id": "value",
    "service_id": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "models": [
    {
      "attrs": [
        {
          "displayName": {
            "en_US": "Name",
            "zh_CN": "Name"
          },
          "enumInfo": [],
          "is_display": false,
          "jsonPath": "$.name",
          "length": 128,
          "name": "name",
          "type": "string"
        },
        {
          "displayName": {
            "en_US": "authType",
            "zh_CN": "Authentication type"
          },
          "enumInfo": [
            {
              "en_US": "IAM",
              "value": "IAM",
              "zh_CN": "IAM authentication"
            },
            {
              "en_US": "NONE",
              "value": "NONE",
              "zh_CN": "Non-authentication"
            }
          ],
          "is_display": false,
          "jsonPath": "$.properties.authType",
          "length": 128,
          "name": "auth_type",
          "type": "enum"
        }
      ],
      "category": "ServiceStage",
      "console_endpoint_id": "servicestage",
      "description": {
        "en_US": "ServiceStage",
        "zh_CN": "Application Management and O\u0026M Platform"
      },
      "dimension": [
        "engine_id"
      ],
      "displayName": {
        "en_US": "ServiceStage",
        "zh_CN": "Application Management and O\u0026M Platform"
      },
      "endpoint_id": "servicestage",
      "id": "ad77fc48-ed9e-4979-bb90-26d4ce062806",
      "name": "CLOUD_CSE_ENGINES",
      "name_space": "SVC.CSE",
      "regionId": "global",
      "region_endpoint_id": "servicestage",
      "rmUrl": "/providers/servicestage/v1/domains/1/regions/{region_id}/cseEngines?nextToken={page_next}\u0026limit={page_limit}",
      "serviceId": "servicestage",
      "showModel": false,
      "supportPerformance": false
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
