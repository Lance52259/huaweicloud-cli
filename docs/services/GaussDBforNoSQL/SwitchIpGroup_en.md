# SwitchIpGroup

This API is used to set the IP address access blacklist and whitelist for the instance load balancer.  You can select only one of the blacklist and whitelist. The previous settings are overwritten each time this API is called.  After the function is disabled, the source IP address of the connection is not restricted.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/lb/access-control`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --enabled
    required    boolean    body    true: enabled. false: disabled.
  --ip_groups.[N].ip
    required    string    body    IP address or network segment. IPv4 and IPv6 are supported.
  --type
    required    string    body    Type option. The options are as follows: - whiteList: indicates the whitelist. Only the specified IP address or network segment can be accessed. - blackList: indicates the blacklist. The specified IP address or network segment cannot be accessed.
  --ip_groups.[N].description
    optional    string    body    Remarks. The value contains a maximum of 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL SwitchIpGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL SwitchIpGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enabled": true,
    "ip_groups": [
      {
        "description": "some description",
        "ip": "123.123.123.0/24"
      }
    ],
    "type": "blackList"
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
hcloud GaussDBforNoSQL SwitchIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
