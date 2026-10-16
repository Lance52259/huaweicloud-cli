# ListMultiCloudResources

Querying Resources of a User in a Cloud Vendor

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/multicloud-resources`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    required    integer    query    Maximum number of returned
  --vendor
    required    string    query    Cloud vendors
  --marker
    optional    string    query    Pagination parameter, The marker information returned in the previous request is used as the input to obtain the current page
  --name_list
    optional    array<string>    query    Resource name
  --region_id_list
    optional    array<string>    query    region id list
  --resource_id_list
    optional    array<string>    query    Resource ID list
  --type
    optional    string    query    Resource Type
```

## Examples

1. Run `hcloud COC ListMultiCloudResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListMultiCloudResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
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

```bash
hcloud COC ListMultiCloudResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    CMDB generate uuid
  data.[N].resource_id
    string    Specifies the resource ID stored on the cloud vendor
  data.[N].name
    string    Resource name
  data.[N].vendor
    string    Cloud vendor
  data.[N].type
    string    Resource type
  data.[N].datasource
    string    Cloud vendor account ID
  data.[N].region_id
    string    regionId
  data.[N].zone_id
    string    zone id
  data.[N].agent_id
    string    uniagent id
  data.[N].agent_state
    string    uniagent state
  data.[N].properties.{*}
    object    Detailed resource attributes
  data.[N].ingest_properties.{*}
    string    ingest properties
  data.[N].inner_ip
    string    inner ip
  data.[N].is_associate_group
    boolean    Indicates whether the group is associated with the specified group.
  data.[N].associated_group_list.[N]
    array<string>    List of group information associated with the resources.
  data.[N].create_time
    string    Time when a resource is created
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
