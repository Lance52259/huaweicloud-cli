# CollectAllResourcesSummary

Query the resource overview of the current account. The current user must have the resourcecenter::listResourceSummary permission.

- Service: RC (RC)
- API Version: v1
- Request: `GET /v1/resource-center/all-resources/summary`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ep_id
    optional    array    query    Enterprise project ID list
  --name
    optional    string    query    Resource name
  --project_id
    optional    array    query    Project ID
  --region_id
    optional    array    query    Region ID list
  --tags
    optional    array    query    Tag list
  --type
    optional    array    query    Resource type (provider.type)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RC CollectAllResourcesSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RC CollectAllResourcesSummary --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "ep_id": [
      "value1"
    ],
    "name": "value",
    "project_id": [
      "value1"
    ],
    "region_id": [
      "value1"
    ],
    "tags": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RC CollectAllResourcesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].provider
    string    Cloud service name
  [N].types.[N].type
    string    Resource type name
  [N].types.[N].regions.[N].region_id
    string    Region ID
  [N].types.[N].regions.[N].count
    integer    Number of this resource type in the current region
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "provider": "obs",
    "types": [
      {
        "regions": [
          {
            "count": 5,
            "region_id": "regionid1"
          }
        ],
        "type": "buckets"
      }
    ]
  },
  {
    "provider": "ecs",
    "types": [
      {
        "regions": [
          {
            "count": 1,
            "region_id": "regionid2"
          }
        ],
        "type": "cloudservers"
      }
    ]
  }
]
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
