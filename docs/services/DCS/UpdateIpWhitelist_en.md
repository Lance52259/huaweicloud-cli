# UpdateIpWhitelist

This API is used to configure IP address whitelist groups for a specific instance, including creating, disabling, editing, and deleting a whitelist.

- Service: DCS (DCS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instance/{{instance_id}}/whitelist`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --enable_whitelist
    required    boolean    body    Whether to enable the whitelist. The options are **true** and **false**.
  --whitelist.[N].group_name
    required    string    body    Whitelist group name. A maximum of four groups can be created for each instance.
  --whitelist.[N].ip_list.[N]
    required    array<string>    body    List of IP addresses in the whitelist group. A maximum of 20 IP addresses or IP address ranges can be added to an instance. Separate multiple IP addresses or IP address ranges with commas (,). IP address 0.0.0.0 and IP address range 0.0.0/0 are not supported.
  --instance_id
    optional    string    body    Instance ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS UpdateIpWhitelist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS UpdateIpWhitelist --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enable_whitelist": true,
    "instance_id": "5560df16-cebf-4473-95c4-d1b573c16e79",
    "whitelist": [
      {
        "group_name": "test001",
        "ip_list": [
          {}
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS UpdateIpWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
