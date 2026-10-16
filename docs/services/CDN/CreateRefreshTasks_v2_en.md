# CreateRefreshTasks

This API is used to create a cache refreshing task.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/content/refresh-tasks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    optional    string    query    Enterprise project to which the cache refreshing task is added. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --refresh_task.urls.[N]
    required    array<string>    body    A URL must contain **http://** or **https://**. A URL can contain up to 4,096 characters. Enter up to 1,000 URLs or 100 directories and separate them by commas (,), for example. **url1, url2**.
      > - If a URL contains Chinese characters, refresh both this URL (**zh_url_encode** disabled) and its encoded URL (**zh_url_encode** enabled).
      > - If a URL contains spaces, escape spaces in the URL and disable **URL Encode**.
  --refresh_task.mode
    optional    string    body    Directory refreshing mode. The options are **all** (refresh all resources in the directory) and **detect_modify_refresh** (refresh changed resources in the directory). The default value is **all**.
  --refresh_task.type
    optional    string    body    Type of cached content to be refreshed. Possible values: **file** and **directory**. Default value: **file**.
  --refresh_task.zh_url_encode
    optional    boolean    body    Whether to encode Chinese characters in URLs before cache purge. The value **false** indicates that this function is disabled, and **true** indicates that this function is enabled. After the function is enabled, cache is purged only for transcoded URLs.
```

## Examples

1. Run `hcloud CDN CreateRefreshTasks/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN CreateRefreshTasks/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "refresh_task": {
      "mode": "value",
      "type": "value",
      "urls": [
        {}
      ],
      "zh_url_encode": true
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CDN CreateRefreshTasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "refresh_task": "7620242"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
