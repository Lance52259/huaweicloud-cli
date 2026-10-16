# CountGroupRmsResourceRelations

Query the total number of resources associated with the group.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/group-resource-relations/count`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --provider
    required    string    query    cloud service name.
  --type
    required    string    query    cloud service resource types.
  --vendor
    required    string    query    manufacturer information
  --agent_state
    optional    string    query    agent state.
  --application_id
    optional    string    query    application id.
  --az_id
    optional    string    query    availability zone id.
  --group_id
    optional    string    query    group id.
  --image_name
    optional    string    query    image name.
  --ip
    optional    string    query    cloud resource ip.
  --ip_type
    optional    string    query    ip type.
  --name
    optional    string    query    cloud resource name.
  --os_type
    optional    string    query    system type.
  --region_id
    optional    string    query    region id.
  --resource_id_list
    optional    array<string>    query    resource id list.
  --status
    optional    string    query    cloud resource status.
  --tag
    optional    string    query    cloud resource tag.
```

## Examples

1. Run `hcloud COC CountGroupRmsResourceRelations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CountGroupRmsResourceRelations --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "agent_state": "value",
    "application_id": "value",
    "az_id": "value",
    "group_id": "value",
    "image_name": "value",
    "ip": "value",
    "ip_type": "value",
    "name": "value",
    "os_type": "value",
    "provider": "value",
    "region_id": "value",
    "resource_id_list": [
      "value1"
    ],
    "status": "value",
    "tag": "value",
    "type": "value",
    "vendor": "value"
  }
}
```

```bash
hcloud COC CountGroupRmsResourceRelations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    integer    number of cloud resources
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": 14
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
