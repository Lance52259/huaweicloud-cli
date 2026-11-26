# DeleteRelease

This API is used to delete a release.

- Service: CCE (CCE)
- API Version: v3
- Request: `DELETE /cce/cam/v3/clusters/{{cluster_id}}/namespace/{{namespace}}/releases/{{name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --name
    required    string    path    **Definition** 
    Release name 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --namespace
    required    string    path    **Definition** 
    Namespace to which a chart release belongs 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --show_resources
    optional    string    query    **Definition** 
    Whether to display the resource information of a release 
    **Constraints** 
    N/A 
    **Range** 
    If this parameter is set to **true**, the resource information of the release will be displayed. If this parameter is not specified, the resource information is not displayed by default. 
    **Default Value** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE DeleteRelease/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE DeleteRelease/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "name": "value",
    "namespace": "value"
  },
  "query": {
    "show_resources": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE DeleteRelease/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    **Definition** 
    Result of deleting a release 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"\"Delete release test successfully.\""
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
