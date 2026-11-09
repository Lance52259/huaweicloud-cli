# CreateLinkAggregationGroup

This API is used to create a LAG. Before creating a LAG, you need to request connections.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dcaas/link-aggregation-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --link_aggregation_group.admin_state_up
    optional    boolean    body    Specifies the administrative status of the LAG.
  --link_aggregation_group.description
    optional    string    body    Provides supplementary information about the LAG.
  --link_aggregation_group.direct_connect_ids.[N]
    optional    array<string>    body    Lists the IDs of connections added to the LAG.
  --link_aggregation_group.enterprise_project_id
    optional    string    body    Specifies the ID of the enterprise project that the LAG belongs to.
  --link_aggregation_group.ies_id
    optional    string    body    Specifies the ID of the CloudPond site that the LAG belongs to. This parameter is not specified for non-CloudPond sites.
  --link_aggregation_group.min_up_num
    optional    integer    body    Specifies the lower threshold of active links in a LAG. When the number of active links is smaller than the lower threshold, the LAG status changes to **Down**.
  --link_aggregation_group.name
    optional    string    body    Specifies the LAG name.
  --link_aggregation_group.region_id
    optional    string    body    Specifies the ID of the region where the LAG is created.
  --link_aggregation_group.tags.[N].key
    optional    string    body    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  --link_aggregation_group.tags.[N].value
    optional    string    body    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  --link_aggregation_group.tenant_id
    optional    string    body    Specifies the project ID.
  --link_aggregation_group.work_mode
    optional    string    body    Specifies the negotiation mode of the LAG. If this parameter is set to **Manual**, you need to manually specify the load configuration. If this parameter is set to **Static**, the two ends negotiate with each other through LACP.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC CreateLinkAggregationGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC CreateLinkAggregationGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "link_aggregation_group": {
      "admin_state_up": true,
      "description": "string",
      "direct_connect_ids": [
        {}
      ],
      "enterprise_project_id": "string",
      "ies_id": "string",
      "min_up_num": 0,
      "name": "string",
      "region_id": "string",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "tenant_id": "string",
      "work_mode": "Manual"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC CreateLinkAggregationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the request ID.
  link_aggregation_group.id
    string    Specifies the LAG ID.
  link_aggregation_group.tenant_id
    string    Specifies the project ID.
  link_aggregation_group.name
    string    Specifies the LAG name.
  link_aggregation_group.description
    string    Provides supplementary information about the LAG.
  link_aggregation_group.work_mode
    string    Specifies the negotiation mode of the LAG: static or LACP.
  link_aggregation_group.min_up_num
    integer    Specifies the lower threshold of active links in a LAG. When the number of active links is smaller than the lower threshold, the LAG status changes to **Down**.
  link_aggregation_group.device_id
    string    Specifies the ID of the device on which the LAG is used.
  link_aggregation_group.status
    string    Specifies the LAG status.
  link_aggregation_group.admin_state_up
    boolean    Specifies the administrative status of the LAG.
  link_aggregation_group.enterprise_project_id
    string    Specifies the ID of the enterprise project that the LAG belongs to.
  link_aggregation_group.apply_time
    string    Specifies the time when the LAG was requested. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  link_aggregation_group.create_time
    string    Specifies the time when the LAG was created. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  link_aggregation_group.delete_time
    string    Specifies the time when the LAG was deleted. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  link_aggregation_group.public_border_group
    string    Specifies the public border group corresponding to the AZ where the LAG is used.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "link_aggregation_group": {
    "admin_state_up": null,
    "apply_time": "2023-06-14T07:29:25.000Z",
    "create_time": "2023-06-14T07:29:25.000Z",
    "description": "to idc1",
    "device_id": "26.151.63.100",
    "enterprise_project_id": 0,
    "id": "a7c5ce8a-62a8-433e-94af-d1894effce59",
    "min_up_num": 1,
    "name": "Lag01-02",
    "public_border_group": null,
    "status": "DOWN",
    "tenant_id": "ed28c294165741faaeccab26913122a1",
    "work_mode": "Static"
  },
  "request_id": "9a4f4dfc4fb2fc101e65bba07d908535"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
