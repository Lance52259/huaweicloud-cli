# ListVolumes

Obtain the cloud storage list.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/volumes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --resource_type
    required    string    query    Resource type. Options: OBS and SFS.
```

## Examples

```bash
hcloud CAE ListVolumes --cli-profile=profileName --project_id=value --X-Environment-ID=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: Volume.
  items.[N].id
    string    Cloud storage ID.
  items.[N].resource_info.{*}
    string    Storage resource details.
  items.[N].resource_name
    string    Cloud storage name.
  items.[N].resource_type
    string    Resource type. Options: obs and sfs.
  items.[N].resource_sub_type
    string    Storage resource subtype.
  items.[N].access
    string    User access key.
  items.[N].time
    string    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Volume\",\n  \"items\": [\n    {\n      \"id\": \"a061934d-52e3-4b36-aea7-6c51879f84c9\",\n      \"resource_name\": \"test\",\n      \"resource_sub_type\": \"parallel_file_system\",\n      \"resource_info\": {\n        \"capacity\": \"0.00MB\",\n        \"obsType\": \"STANDARD\",\n        \"region\": \"region\"\n      },\n      \"access\": \"xxx\",\n      \"time\": \"2023-02-08T09:31:39.858115Z\"\n    },\n    {\n      \"id\": \"bef119d0-c7d1-4b58-9794-8b74faf80a59\",\n      \"resource_name\": \"test-nacos\",\n      \"resource_sub_type\": \"object_bucket\",\n      \"resource_info\": {\n        \"capacity\": \"0.00MB\",\n        \"obsType\": \"STANDARD\",\n        \"region\": \"region\"\n      },\n      \"access\": \"xxx\",\n      \"time\": \"2023-02-08T09:31:49.232412Z\"\n    },\n    {\n      \"id\": \"ece8ebcd-3f1e-4175-98ea-369036acbfce\",\n      \"resource_name\": \"test-nginx\",\n      \"resource_sub_type\": \"parallel_file_system\",\n      \"resource_info\": {\n        \"capacity\": \"0.00MB\",\n        \"obsType\": \"STANDARD\",\n        \"region\": \"region\"\n      },\n      \"access\": \"xxx\",\n      \"time\": \"2023-02-15T03:24:08.146911Z\"\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
