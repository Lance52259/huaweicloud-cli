# UpdateRoute

This interface is used to update cluster routing.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/route`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID to be operated on.
  --configkey
    required    string    body    Routing IP address, the server IP where the public source data is located. It cannot start with 0.
  --configtype
    required    string    body    Operation type. add_ip is for adding cluster routes, and del_ip is for deleting cluster routes.
  --configvalue
    required    string    body    Routing subnet mask. If the IP address above is 16 bits, the subnet mask can be filled in as 255.255.0.0; if it is 24 bits, the subnet mask should be filled in as 255.255.255.0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UpdateRoute/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateRoute/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configkey": "10.5.2.1",
    "configtype": "add_ip",
    "configvalue": "255.255.255.255"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS UpdateRoute/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
