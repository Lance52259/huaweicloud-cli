# ListGroupOtherResourceRelations

Query IDC resources associated with the group.

- Service: COC (COC)
- API Version: v1
- Request: `GET 02 /v1/group-resource-relations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    number of entries displayed per page in pagination query.
  --type
    required    string    query    resource type
  --vendor
    required    string    query    manufacturer information.
  --agent_state
    optional    string    query    agent state.
  --application_id
    optional    string    query    application id.
  --az_id
    optional    string    query    availability zone id.
  --charging_mode
    optional    string    query    billing type
  --component_id
    optional    string    query    component id.
  --flavor_name
    optional    string    query    specification name.
  --group_id
    optional    string    query    group id.
  --image_name
    optional    string    query    image name.
  --ip
    optional    string    query    cloud resource ip.
  --ip_list
    optional    array<string>    query    ip list.
  --ip_type
    optional    string    query    ip type.
  --is_collected
    optional    boolean    query    is collected
  --name
    optional    string    query    cloud resource name.
  --offset
    optional    string    query    Pagination query offset, indicating the query starts from this offset.
  --os_type
    optional    string    query    os type.
  --region_id
    optional    string    query    region id list.
  --resource_id_list
    optional    array<string>    query    resource id list.
  --status
    optional    string    query    cloud resource status
  --tag
    optional    string    query    cloud resource tag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListGroupOtherResourceRelations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListGroupOtherResourceRelations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "agent_state": "value",
    "application_id": "value",
    "az_id": "value",
    "charging_mode": "value",
    "component_id": "value",
    "flavor_name": "value",
    "group_id": "value",
    "image_name": "value",
    "ip": "value",
    "ip_list": [
      "value1"
    ],
    "ip_type": "value",
    "is_collected": true,
    "limit": 1,
    "name": "value",
    "offset": "value",
    "os_type": "value",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListGroupOtherResourceRelations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    group resource association uuid
  data.[N].domain_id
    string    domain id.
  data.[N].cmdb_resource_id
    string    cmdb uuid
  data.[N].group_id
    string    group id
  data.[N].group_name
    string    group name
  data.[N].resource_id
    string    resource id.
  data.[N].name
    string    resource name.
  data.[N].type
    string    resource type.
  data.[N].is_delegated
    boolean    whether delegated
  data.[N].region_id
    string    region id.
  data.[N].inner_ip
    string    inner ip
  data.[N].zone_id
    string    zone id
  data.[N].is_host
    boolean    whether host
  data.[N].agent_id
    string    uniagent id
  data.[N].agent_state
    string    uniagent state
  data.[N].datasource
    string    cloud service provider account id.
  data.[N].description
    string    description.
  data.[N].properties.{*}
    object    other attributes.
  data.[N].ingest_properties.{*}
    object    Describe the additional information recorded by the view system when collecting this resource
  data.[N].xrn
    string    equipment Identification
  data.[N].create_time
    string    create time
  data.[N].update_time
    string    update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "agent_id": "00000000000000000000000000000000",
      "agent_state": "ONLINE",
      "cmdb_resource_id": "123e4567-e89b-12d3-a456-426614174001",
      "create_time": "2023-10-01T12:00:00Z",
      "datasource": "123e4567",
      "description": "This is an example resource.",
      "domain_id": "00000000000000000000000000000000",
      "group_id": "123e4567e89b12d3",
      "group_name": "Example Group",
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "ingest_properties": {
        "ingest_key1": {
          "ingest_value": "ingest_value1"
        }
      },
      "inner_ip": "x.x.x.x",
      "is_delegated": true,
      "is_host": true,
      "name": "Example Resource",
      "properties": {
        "key1": {
          "value": "value1"
        },
        "key2": {
          "value": "value2"
        }
      },
      "region_id": "us-west-1",
      "resource_id": "123e4567-e89b-12d3-a456-426614174002",
      "type": "VM",
      "update_time": "2023-10-01T12:00:00Z",
      "xrn": "xrn:example:resource",
      "zone_id": "us-west-1a"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
