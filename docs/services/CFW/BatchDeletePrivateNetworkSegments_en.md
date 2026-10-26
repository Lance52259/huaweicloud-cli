# BatchDeletePrivateNetworkSegments

Delete the private CIDR block based on the private CIDR block **conf_id** entered by the user.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v2/{{project_id}}/firewall/{{fw_instance_id}}/east-west/private-network-segments/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --conf_ids.[N]
    required    array<string>    body    **Definition**
    List of deleted private CIDR block IDs, which can be obtained by calling the API for [Obtaining Private CIDR Block Information]. The IDs can be obtained from **data.private_network_list.conf_id** in the returned value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW BatchDeletePrivateNetworkSegments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW BatchDeletePrivateNetworkSegments --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "conf_ids": [
      {}
    ]
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW BatchDeletePrivateNetworkSegments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    **Definition**
    Firewall ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "48e074e4-3b1a-448b-a17f-2fd2a12df1d2"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00000008",
  "error_msg": "Internal system error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
