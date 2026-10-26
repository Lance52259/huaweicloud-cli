# UpdateChart

This API is used to update a chart.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /v2/charts/{{chart_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --chart_id
    required    string    path    **Definition** 
    Chart ID 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --content
    required    file    formData    **Definition** 
    Chart package file 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --parameters
    optional    string    formData    **Definition** 
    Parameter configurations for uploading a chart, for example, **{\"override\":true,\"skip_lint\":true,\"source\":\"package\"}** 
    **Constraints** 
    N/A 
    **Range** 
    - **skip_lint**: whether to verify the uploaded chart 
    - **override**: whether to override an existing chart 
    - **visible**: whether the chart is visible 
    
    **Default Value** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE UpdateChart/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE UpdateChart/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "content": "path/to/file",
    "parameters": "value"
  },
  "path": {
    "chart_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE UpdateChart/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Chart ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Chart name
    **Constraints**
    A maximum of 64 characters are allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  values
    string    **Definition**
    Chart value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  translate
    string    **Definition**
    Chart translation resources
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instruction
    string    **Definition**
    Chart introduction
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  version
    string    **Definition**
    Chart version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  description
    string    **Definition**
    Chart description
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  source
    string    **Definition**
    Chart source
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  icon_url
    string    **Definition**
    URL to the chart icon
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  public
    boolean    **Definition**
    Whether the chart is public
    **Constraints**
    N/A
    **Range**
    - **true**: The chart is public.
    - **false** : The chart is not public.
    
    **Default Value**
    false
  chart_url
    string    **Definition**
    URL to the chart
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  create_at
    string    **Definition**
    Creation time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  update_at
    string    **Definition**
    Update time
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
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
