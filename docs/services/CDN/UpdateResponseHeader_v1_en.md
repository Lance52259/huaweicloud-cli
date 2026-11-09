# UpdateResponseHeader

This API is used to add or modify response headers.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/response-header`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateResponseHeader/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateResponseHeader/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "headers": {
      "Access-Control-Allow-Methods": "string",
      "Access-Control-Allow-Origin": "string",
      "Access-Control-Expose-Headers": "string",
      "Access-Control-Max-Age": "string",
      "Content-Disposition": "string",
      "Content-Language": "string"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateResponseHeader/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
