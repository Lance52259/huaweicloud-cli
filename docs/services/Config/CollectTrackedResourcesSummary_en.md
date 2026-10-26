# CollectTrackedResourcesSummary

Querying resource overview recorded by the resource recorder in the current account

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/tracked-resources/summary`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --ep_id.[N]
    optional    array<string>    query    Specifies the list of enterprise project IDs.
  --name
    optional    string    query    Specifies the resource name.
  --project_id.[N]
    optional    array<string>    query    Specifies the project ID.
  --region_id.[N]
    optional    array<string>    query    Specifies the region ID list.
  --resource_deleted
    optional    boolean    query    Indicating whether deleted resources need to be returned. This parameter is set to false by default.
  --tags.[N]
    optional    array<string>    query    Specifies tags.
  --type.[N]
    optional    array<string>    query    Specifies the resource type (provider.type).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config CollectTrackedResourcesSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CollectTrackedResourcesSummary --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "ep_id.[N]": [
      "value1"
    ],
    "name": "value",
    "project_id.[N]": [
      "value1"
    ],
    "region_id.[N]": [
      "value1"
    ],
    "resource_deleted": true,
    "tags.[N]": [
      "value1"
    ],
    "type.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config CollectTrackedResourcesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "provider": "ecs",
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
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
