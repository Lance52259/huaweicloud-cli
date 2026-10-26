# BatchDeleteInstances

This API is used to delete multiple DCS instances at a time.

- Service: DCS (DCS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --all_failure
    optional    boolean    query    Whether to delete all DCS instances that failed to be created. The options are as follows:
     - **true**: all instances that fail to be created are deleted. In this case, the **instances** parameter in the request can be empty.
     - **false** or other values: The DCS instances specified by the **instances** parameter will be deleted.
  --instances.[N]
    optional    array<string>    body    List of instance IDs.
    
     This parameter is set only when the **all_failure** parameter in the URI is set to **false** or another value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS BatchDeleteInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS BatchDeleteInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instances": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "all_failure": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS BatchDeleteInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].result
    string    Instance deletion result. Options: **success** and **failed**.
  results.[N].instance
    string    DCS instance ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "instance": "54602a9d-5e22-4239-9123-77e350df4a34",
      "result": "success"
    },
    {
      "instance": "7166cdea-dbad-4d79-9610-7163e6f8b640",
      "result": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
