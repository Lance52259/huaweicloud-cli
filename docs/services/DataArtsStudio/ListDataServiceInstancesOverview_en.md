# ListDataServiceInstancesOverview

This API is used to query the cluster overview information list.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/instances/overview`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --create_user
    optional    string    query    Creator name.
  --limit
    optional    integer    query    Maximum number of records that can be queried.
  --name
    optional    string    query    Cluster Name
  --offset
    optional    integer    query    Start coordinate of the query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListDataServiceInstancesOverview --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListDataServiceInstancesOverview --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_user": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListDataServiceInstancesOverview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of clusters
  scale_down
    boolean    Specifies whether scale-in is supported.
  scale_out
    boolean    Specifies whether capacity expansion is supported.
  instances.[N].id
    string    Cluster ID
  instances.[N].name
    string    Cluster name
  instances.[N].description
    string    Provides supplementary information about the cluster.
  instances.[N].external_address
    string    External IP address.
  instances.[N].intranet_address
    string    Internal IPv4 address.
  instances.[N].intranet_address_ipv6
    string    Internal IPv6 address.
  instances.[N].public_zone_id
    string    Public zone ID.
  instances.[N].public_zone_name
    string    Specifies the public zone name.
  instances.[N].private_zone_id
    string    Specifies the private zone ID.
  instances.[N].private_zone_name
    string    Specifies the private zone name.
  instances.[N].enterprise_project_id
    string    Enterprise project ID
  instances.[N].create_time
    integer    Time when the bandwidth was specified.
  instances.[N].create_user
    string    Creator.
  instances.[N].current_namespace_publish_api_num
    integer    Number of APIs that have been published in the current workspace.
  instances.[N].all_namespace_publish_api_num
    integer    Number of APIs that have been published in all workspaces.
  instances.[N].api_publishable_num
    integer    Specifies the total API quota of a cluster.
  instances.[N].deletable
    boolean    Specifies whether a cluster can be deleted.
  instances.[N].charge_status
    string    Charging status of a cluster. The options are as follows: NO_CHARGE: not charged; CHARGED: charged; GRACE: grace period; RETENTION: retention period.
  instances.[N].order_id
    string    Order ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "action_progress": null,
      "all_namespace_publish_api_num": 1,
      "api_publishable_num": 500,
      "charge_status": "CHARGED",
      "create_time": 1708400912000,
      "create_user": "ei_dayu_y00321344_01",
      "current_namespace_publish_api_num": 1,
      "deletable": true,
      "description": "",
      "enterprise_project_id": "0",
      "expire_time": null,
      "external_address": "100.85.122.140",
      "id": "c830776ec23fdffe237a44845f871180",
      "instance_status": null,
      "intranet_address": "192.168.0.157",
      "intranet_address_ipv6": "2407:c080:11f0:535:8b8f:1825:a0d8:669",
      "name": "dlm_HCS_20240205",
      "order_id": "c0c3fd9770a54baa8a430ef82218732f",
      "order_type": null,
      "period_type": null,
      "private_zone_id": null,
      "private_zone_name": null,
      "public_zone_id": null,
      "public_zone_name": null,
      "subscribtion_id": null
    }
  ],
  "scale_down": false,
  "scale_out": false,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
