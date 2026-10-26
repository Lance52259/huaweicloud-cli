# CountResources

Query the total number of user resources .

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/resources/count`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider
    required    string    query    cloud service name.
  --type
    required    string    query    resource type name.
  --agent_state
    optional    string    query    agent status.
  --application_id
    optional    string    query    cloud resource application id.
  --az_id
    optional    string    query    availability zone id.
  --cce_cluster_id
    optional    string    query    CCE cluster ID
  --charging_mode
    optional    string    query    billing types for cloud servers
  --component_id
    optional    string    query    cloud resource component id.
  --ep_id
    optional    string    query    enterprise project ID
  --flavor_name
    optional    string    query    cloud resource specification name.
  --group_id
    optional    string    query    cloud resource group id.
  --image_name
    optional    string    query    image name, fuzzy match.
  --ip
    optional    string    query    cloud resource ip.
  --ip_type
    optional    string    query    IP type, fixed: internal network IP, floating: elastic public IP.
  --is_collected
    optional    boolean    query    whether collected.
  --is_delegated
    optional    string    query    whether hosted.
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
    optional    string    query    cloud resource tags.
  --tag_key
    optional    string    query    cloud resource label key.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CountResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CountResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "agent_state": "value",
    "application_id": "value",
    "az_id": "value",
    "cce_cluster_id": "value",
    "charging_mode": "value",
    "component_id": "value",
    "ep_id": "value",
    "flavor_name": "value",
    "group_id": "value",
    "image_name": "value",
    "ip": "value",
    "ip_type": "value",
    "is_collected": true,
    "is_delegated": "value",
    "name": "value",
    "os_type": "value",
    "provider": "value",
    "region_id": "value",
    "resource_id_list": [
      "value1"
    ],
    "status": "value",
    "tag": "value",
    "tag_key": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CountResources --cli-profile=profileName --cli-jsonInput=request.json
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
  "data": 54
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
