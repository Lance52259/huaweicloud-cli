# ListCaptureResult

This API is used to obtain packet capture task results.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/capture-task/capture-result`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --task_id
    required    string    query    Packet capture task ID, which can be obtained by calling the [API for querying packet capture tasks](ListCaptureTask.xml). Find the value in **data.records.task_id** (The period [.] is used to separate different levels of objects).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --ip
    optional    array<string>    query    Specified EIP.
  --type
    optional    integer    query    Whether to download from a specified EIP: **0** (no), **1** (yes).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListCaptureResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListCaptureResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "ip": [
      "value1"
    ],
    "task_id": "value",
    "type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListCaptureResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.captcha
    string    Access code used to open the download link.
  data.expires
    integer    Download link expiration time.
  data.file_list.[N].file_name
    string    File name.
  data.file_list.[N].url
    string    Download link.
  data.file_list.[N].file_path
    string    File path.
  data.request_header.Host
    string    Server.
  data.url
    string    Download link.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "captcha": "696821",
    "expires": 30,
    "url": "testurl"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
