# ListMeteringResources

Query resource information.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/metering/v3.0/metering-unit/resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Language information.
  --domain_id
    optional    string    body    Tenant ID.
  --limit
    optional    integer    body    Maximum number of items displayed on each page. The value ranges from 1 to 100.
  --meter_unit_id
    optional    string    body    ID of a metering unit.
  --region_code
    optional    string    body    Region.
  --res_set_id
    optional    string    body    Resource space ID.
  --resource_name
    optional    string    body    Resource name.
  --resource_type
    optional    string    body    Resource type.
  --start
    optional    integer    body    Start position for pagination query. The query starts from 0 by default. The value range is 0-2147483646.
  --vdc_id
    optional    string    body    VDC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListMeteringResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListMeteringResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain_id": "value",
    "limit": 1,
    "meter_unit_id": "value",
    "region_code": "value",
    "res_set_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "start": 1,
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListMeteringResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "allocate_type": "auto",
      "meter_unit_id": "-1",
      "meter_unit_name": "",
      "region_id": "cn-global-137",
      "region_name": "shenzhen137",
      "res_set_id": "123",
      "res_set_name": "abc",
      "resource_id": "3777baf4-77be-44cc-b13a-a0c22bf087ce",
      "resource_name": "name123",
      "resource_type": "hws.resource.type.volume",
      "resource_type_name": "EVS",
      "vdc_id": "f3a44f11-b069-4385-8a27-022d6d48f93f",
      "vdc_name": "vdc1"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
