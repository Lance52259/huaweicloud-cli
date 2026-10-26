# ListGroupRmsResourceRelations

Query resources associated with the group.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/group-resource-relations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    number of entries displayed per page in pagination query.
  --provider
    required    string    query    cloud service name.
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

Run `hcloud COC ListGroupRmsResourceRelations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListGroupRmsResourceRelations --skeleton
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListGroupRmsResourceRelations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    group resource association uuid.
  data.[N].cmdb_resource_id
    string    cloudcmdb uuid.
  data.[N].group_id
    string    group id.
  data.[N].group_name
    string    group name.
  data.[N].application_id
    string    application id.
  data.[N].resource_id
    string    resource id.
  data.[N].name
    string    resource name.
  data.[N].ep_id
    string    Enterprise project ID.
  data.[N].project_id
    string    project id.
  data.[N].ep_name
    string    enterprise project name
  data.[N].provider
    string    Cloud Service Name.
  data.[N].domain_id
    string    domain id
  data.[N].type
    string    resource type.
  data.[N].region_id
    string    region id
  data.[N].inner_ip
    string    inner ip
  data.[N].agent_id
    string    uniagent id
  data.[N].agent_state
    string    uniagent state
  data.[N].tags.[N].key
    string    Label key.
  data.[N].tags.[N].value
    string    Label value.
  data.[N].ingest_properties
    object    ingest attributes
  data.[N].properties.{*}
    string    attribute
  data.[N].operable
    string    Whether user-defined resources can be managed by instances. ENABLE/DISABLE
  data.[N].create_time
    string    create time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "agent_id": null,
      "agent_state": null,
      "cmdb_resource_id": "687733804dbc6000ac3eaf51",
      "create_time": "2025-07-09T03:38:48.000+00:00",
      "domain_id": "adabd970539e4ebb8141ca2cf3b571f1",
      "ep_id": "0",
      "ep_name": null,
      "group_id": "66055804dc48844adc49eaae",
      "group_name": "RMSaUTODDD",
      "id": "687740684dbc6000ac47f0af",
      "ingest_properties": null,
      "inner_ip": null,
      "name": "cdr-test",
      "operable": null,
      "project_id": "23a154c6e0be4cd282538462825fca67",
      "properties": {
        "clusterChargeMode": "0",
        "clusterEIP": "",
        "clusterEOSVersion": "false",
        "clusterFlavor": "cce.s2.small",
        "clusterOldestVersion": "false",
        "clusterSecGroup": "99000d1a-2f08-419a-a1d7-c02eb6c3b945",
        "clusterStatus": "Available",
        "clusterSubnetId": "22b498de-32fa-46e8-abf4-2be88693f114",
        "clusterType": "VirtualMachine",
        "clusterVersion": "v1.30.10-r10",
        "clusterVpcId": "b6e5c685-d16a-4534-a023-bd67049f5cdd"
      },
      "provider": "cce",
      "region_id": "cn-north-7",
      "resource_id": "38fbefc2-5c76-11f0-8a3e-0255ac100b06",
      "tags": null,
      "type": "clusters"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
