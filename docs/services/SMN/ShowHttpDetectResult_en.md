# ShowHttpDetectResult

This API is used to query the detection result based on **task_id** returned by the HTTP detection.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}/detection/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Specifies the ID of the HTTP detection task.
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
```

## Examples

```bash
hcloud SMN ShowHttpDetectResult --cli-profile=profileName --project_id=value --task_id=value --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  detail.httpCode
    integer    Specifies the HTTP code returned by the endpoint detected. **0** indicates that the user was blacklisted. **-1** indicates that the endpoint did not respond within 5 seconds. **-2** indicates that the queue was full and the HTTP detection task was not executed. Other HTTP codes are the actual values returned by the endpoint.
  detail.httpResponse
    string    Specifies the response body for endpoint detection. If the HTTP code is **0**, **-1**, **-2**, or **2***xx*, the response body content is fixed and defined by SMN. If the HTTP code is not one of the values mentioned above, the response body content is the content returned by the endpoint.
  status
    integer    Specifies the status of the HTTP detection task. **0** indicates that the task was successful and the endpoint was available. **1** indicates that the task was not executed. **2** indicates that the task failed and the endpoint was unavailable.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "detail": {
    "httpCode": 200,
    "httpResponse": "Http endpoint is available."
  },
  "request_id": "e4bde8f67bd64402804011160c9f8772",
  "status": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
