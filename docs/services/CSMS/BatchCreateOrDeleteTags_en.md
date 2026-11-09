# BatchCreateOrDeleteTags

This API is used to add or delete secret tags in batches.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/csms/{{secret_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --secret_id
    required    string    path    Secret ID
  --action
    required    string    body    Operation type. It can be:
              create or delete
  --tags.[N].key
    required    string    body    Name of a tag.
    The tag keys of a secret cannot have duplicate values. A tag key can be used for multiple secrets.
    You can add a maximum of 20 tags to a credential.
    Constraints: The value contains 1 to 128 characters and matches the regular expression "^((?!\\s)(?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)(?<!\\s)$".
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff.
  --tags.[N].value
    optional    string    body    Tag value.
    Constraints: The value contains a maximum of 255 characters and matches the regular expression "^([\\p{L}\\p{Z}\\p{N}_.:\\/=+\\-@]*)$".
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSMS BatchCreateOrDeleteTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS BatchCreateOrDeleteTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "sequence": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "secret_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSMS BatchCreateOrDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
