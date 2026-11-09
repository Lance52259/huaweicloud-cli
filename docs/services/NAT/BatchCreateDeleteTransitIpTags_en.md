# BatchCreateDeleteTransitIpTags

- This API is used to batch add tags to or delete tags from a specified transit IP address.
- TMS needs to use this API to batch manage tags of a specified transit IP address.
- A transit IP address can have up to 10 tags.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v3/{{project_id}}/transit-ips/{{resource_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Specifies the ID of the transit IP address.
  --action
    required    string    body    Specifies the operation to perform.
    The value can be:
    - create
    - delete
  --tags.[N].key
    required    string    body    Specifies any tag that is not included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources not identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  --tags.[N].value
    required    string    body    Specifies the request ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT BatchCreateDeleteTransitIpTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT BatchCreateDeleteTransitIpTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "create",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT BatchCreateDeleteTransitIpTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
