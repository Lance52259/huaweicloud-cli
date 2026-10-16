# ShowResponseHeader

This API is used to query response headers.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/domains/{{domain_id}}/response-header`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
```

## Examples

```bash
hcloud CDN ShowResponseHeader/v1 --cli-profile=profileName --domain_id=value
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
