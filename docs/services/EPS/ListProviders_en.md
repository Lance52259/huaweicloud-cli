# ListProviders

Querying Services Supported by an Enterprise Project

- Service: EPS (EPS)
- API Version: v1
- Request: `GET /v1.0/enterprise-projects/providers`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Number of records to be queried. If this parameter is not passed, the default value 200 is used. The maximum value is 200 and the minimum value is 1.
  --locale
    optional    string    query    Specify the display language.
  --offset
    optional    integer    query    Index position. The query starts from the next data record specified by offset. The value must be a number and cannot be a negative number. The default value is 0.
  --provider
    optional    string    query    Cloud Service Name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EPS ListProviders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EPS ListProviders --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "locale": "value",
    "offset": 1,
    "provider": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EPS ListProviders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  providers.[N].provider
    string    Cloud Service Name
  providers.[N].provider_i18n_display_name
    string    Specifies the cloud service display name. You can set the language by using locale in the parameter.
  providers.[N].resource_types.[N].resource_type
    string    Resource Type Name
  providers.[N].resource_types.[N].resource_type_i18n_display_name
    string    Display name of the resource type. You can set the language by setting the locale parameter.
  providers.[N].resource_types.[N].regions.[N]
    array<string>    Supported regions
  providers.[N].resource_types.[N].global
    boolean    Indicates whether the resource is a global resource.
  total_count
    integer    Total number of supported cloud services
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "providers": [
    {
      "provider": "evs",
      "provider_i18n_display_name": "Elastic Volume Service",
      "resource_types": {
        "global": false,
        "regions": [
          "cn-north-1"
        ],
        "resource_type": "disk",
        "resource_type_i18n_display_name": "volume"
      }
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
