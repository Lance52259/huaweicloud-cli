# ListLocalImageContainers

This API is used to query container information of local images.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/local/containers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    header    Region ID
  --agent_id
    optional    string    query    Agent Id
  --container_id
    optional    string    query    Container ID
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --image_digest
    optional    string    query    Image digest.
  --image_name
    optional    string    query    Image name
  --image_version
    optional    string    query    Image version
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListLocalImageContainers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListLocalImageContainers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_id": "value",
    "container_id": "value",
    "enterprise_project_id": "value",
    "image_digest": "value",
    "image_name": "value",
    "image_version": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListLocalImageContainers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].agent_id
    string    Agent id
  data_list.[N].container_name
    string    Container Name
  data_list.[N].container_id
    string    Container ID
  data_list.[N].host_id
    string    Server ID
  data_list.[N].host_name
    string    Server name
  data_list.[N].pod_id
    string    pod id
  data_list.[N].pod_name
    string    Pod name
  data_list.[N].private_ip
    string    Private IP Address
  data_list.[N].public_ip
    string    EIP
  data_list.[N].entry_point
    string    Start command
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "xxx",
      "container_id": "xxx",
      "container_name": "xxx",
      "entry_point": "xxx",
      "host_id": "xxx",
      "host_name": "xxx",
      "pod_id": "xxx",
      "pod_name": "xxx",
      "private_ip": "xxx",
      "public_ip": "xxx"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
