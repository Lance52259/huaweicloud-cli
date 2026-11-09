# CreateCertificate

This API is used to create a certificate.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/certificates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Environment-ID
    required    string    header    Environment ID.
    - To obtain an environment ID, see [Obtaining the Environment List](ListEnvironments.html) in CAE API Reference.
    - In the response, id under items indicates the environment ID.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --api_version
    required    string    body    API version. Fixed value: v1.
  --kind
    required    string    body    API type. Fixed value: Certificate.
  --metadata.name
    required    string    body    Certificate name.
  --spec.crt
    required    string    body    Certificate content.
  --spec.key
    required    string    body    Private key.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE CreateCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "v1",
    "kind": "Certificate",
    "metadata": {
      "name": "string"
    },
    "spec": {
      "crt": "string",
      "key": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE CreateCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: Certificate.
  items.[N].metadata.id
    string    Certificate ID.
  items.[N].metadata.name
    string    Certificate name.
  items.[N].spec.crt
    string    Certificate content.
  items.[N].spec.key
    string    Private key.
  items.[N].spec.created_at
    string    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Certificate\",\n  \"items\": [\n    {\n      \"metadata\": {\n        \"id\": \"d66c5baf-3ab7-49da-92d6-a44aaad1997d\",\n        \"name\": \"test\"\n      },\n      \"spec\": {\n        \"crt\": \"xxx\",\n        \"key\": \"xxx\",\n        \"created_at\": \"2023-02-28T07:19:49.610098Z\"\n      }\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
