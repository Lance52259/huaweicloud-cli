# CreatePreheatingTasks

This API is used to create a cache preheating task.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/content/preheating-tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    optional    string    query    Enterprise project to which the cache preheating task is added. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --preheating_task
    required    string    body    Cache preheating settings.
  --preheating_task.urls.[N]
    required    array<string>    body    A URL must contain **http://** or **https://**. A URL can contain up to 4,096 characters. Enter up to 1,000 URLs and separate them by commas (,), for example. **url1, url2**. Currently, directory prefetch is not supported.
  --preheating_task.zh_url_encode
    optional    boolean    body    Whether to encode Chinese characters in URLs before cache prefetch. The value **false** indicates that this function is disabled, and **true** indicates that this function is enabled. After the function is enabled, only content of transcoded URLs is prefetched.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN CreatePreheatingTasks/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN CreatePreheatingTasks/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "preheating_task": {
      "urls": [
        {}
      ],
      "zh_url_encode": false
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN CreatePreheatingTasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  preheating_task
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "preheating_task": "7620242"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
