# BatchCreateDeleteNatGatewayTag

- This API is used to batch add or delete tags to or from a public NAT gateway.
- TMS needs to use this API to manage tags of resources in batches.
- A resource can have up to 20 tags.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v3/{{project_id}}/nat_gateways/{{nat_gateway_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --nat_gateway_id
    required    string    path    Specifies the public NAT gateway ID.
  --action
    required    string    body    Specifies the operation to be performed. The value can only be **create** or **delete**.
  --tags.[N].key
    required    string    body    Specifies the tag key. A key can contain up to 128 Unicode characters. **key** cannot be left blank. A key cannot contain ASCII characters (0–31 decimal) nor the following characters:=*<>\,|/
  --tags.[N].value
    required    string    body    Specifies the tag value. Each value can contain up to 255 Unicode characters. If **value** is specified, tags are deleted by key and value. If **value** is not specified, tags are deleted by key. **value** can be an empty string. A value cannot contain ASCII characters (0–31 decimal) nor the following characters:=*<>\,|/
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT BatchCreateDeleteNatGatewayTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT BatchCreateDeleteNatGatewayTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "nat_gateway_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT BatchCreateDeleteNatGatewayTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
