# CountMultiCloudResources

Query the total number of resources a user has on cloud providers (Alibaba Cloud, AWS, Azure, and HCS).

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/multicloud-resources/count`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vendor
    required    string    query    Cloud Service Provider Types
  --name_list
    optional    array<string>    query    Resource Name
  --region_id_list
    optional    array<string>    query    list composed of the IDs of associated regions
  --resource_id_list
    optional    array<string>    query    The list composed of resource IDs selected by the user
  --type
    optional    string    query    Resource Type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CountMultiCloudResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CountMultiCloudResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "name_list": [
      "value1"
    ],
    "region_id_list": [
      "value1"
    ],
    "resource_id_list": [
      "value1"
    ],
    "type": "value",
    "vendor": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CountMultiCloudResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    integer    Number of cloud resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
