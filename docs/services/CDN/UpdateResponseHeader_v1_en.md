# UpdateResponseHeader

This API is used to add or modify response headers.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/response-header`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --headers.Access-Control-Allow-Methods
    optional    string    body    Specifies the methods that can be used by the content to be accessed by the client.
  --headers.Access-Control-Allow-Origin
    optional    string    body    Specifies whether cross-origin resource sharing (CORS) is enabled for the response content.
  --headers.Access-Control-Expose-Headers
    optional    string    body    Specifies the headers that can be exposed as a part of responses to requests from other clients.
  --headers.Access-Control-Max-Age
    optional    string    body    Specifies how long the information provided by the **Access-Control-Allow-Methods** and **Access-Control-Allow-Headers** can be cached.
  --headers.Content-Disposition
    optional    string    body    Specifies the format in which the response content is displayed.
  --headers.Content-Language
    optional    string    body    Specifies the languages that the visitor wants to use.
```

## Examples

1. Run `hcloud CDN UpdateResponseHeader/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateResponseHeader/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "headers": {
      "Access-Control-Allow-Methods": "value",
      "Access-Control-Allow-Origin": "value",
      "Access-Control-Expose-Headers": "value",
      "Access-Control-Max-Age": "value",
      "Content-Disposition": "value",
      "Content-Language": "value"
    }
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CDN UpdateResponseHeader/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  headers.Content-Disposition
    string    Specifies the format in which the response content is displayed.
  headers.Content-Language
    string    Specifies the languages that the visitor wants to use.
  headers.Access-Control-Allow-Origin
    string    Specifies whether cross-origin resource sharing (CORS) is enabled for the response content.
  headers.Access-Control-Allow-Methods
    string    Specifies the methods that can be used by the content to be accessed by the client.
  headers.Access-Control-Max-Age
    string    Specifies how long the information provided by the **Access-Control-Allow-Methods** and **Access-Control-Allow-Headers** can be cached.
  headers.Access-Control-Expose-Headers
    string    Specifies the headers that can be exposed as a part of responses to requests from other clients.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "headers": {
    "Access-Control-Max-Age": "86400",
    "Content-Disposition": "test.xml",
    "Content-Language": "en-US"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
