# BatchDeleteLoadbalancerTags

This API is used to batch delete tags from a load balancer.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST 01 /v2.0/{{project_id}}/loadbalancers/{{loadbalancer_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    Specifies the load balancer ID.
  --action
    required    string    body    Specifies the operation type.
    The value can only be **delete**, indicating deleting a tag.
  --tags.[N].key
    required    string    body    Specifies the tag key. A key can contain a maximum of 36 Unicode characters. **key** must be specified.
    This parameter is not verified in the search process.
    It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
  --tags.[N].value
    required    string    body    Specifies the tag values. Each value can contain a maximum of 255 Unicode characters. If **values** is an empty list, it indicates **any_value**. All values of a tag key are in the OR relationship. It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB BatchDeleteLoadbalancerTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB BatchDeleteLoadbalancerTags/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "delete",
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
hcloud ELB BatchDeleteLoadbalancerTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
