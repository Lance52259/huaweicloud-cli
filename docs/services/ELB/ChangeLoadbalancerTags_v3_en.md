# ChangeLoadbalancerTags

This API is used to batch add tags to or delete tags from a load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/loadbalancers/{{loadbalancer_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --action
    required    string    body    **Definition**: Specifies the operation type.
    
    **Constraints**: N/A
    
    **Range**:
    + **create**: adds a tag.
    + **delete**: deletes a tag.
  --tags.[N].key
    required    string    body    **Definition**: Specifies the tag key.
    
    **Constraints**: The key cannot be left blank.
    
    **Range**: A key can contain a maximum of 36 Unicode characters. It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
    
    **Default value**: N/A
  --tags.[N].value
    required    string    body    **Definition**: Specifies the tag value.
    
    **Constraints**: The value must be specified when you delete a tag.
    
    **Range**: A value can contain a maximum of 255 Unicode characters. It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ChangeLoadbalancerTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ChangeLoadbalancerTags/v3 --skeleton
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
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ChangeLoadbalancerTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
