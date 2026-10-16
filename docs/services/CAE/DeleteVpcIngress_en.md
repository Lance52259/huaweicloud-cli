# DeleteVpcIngress

Delete the configuration for the VPC to access the CAE environment.

- Service: CAE (CAE)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/cae/vpc-ingress/{{vpc_ingress_id}}`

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
  --vpc_ingress_id
    required    string    path    Configuration ID for the VPC to access the CAE environment.
```

## Examples

```bash
hcloud CAE DeleteVpcIngress --cli-profile=profileName --project_id=value --X-Environment-ID=value --vpc_ingress_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the job for creating an ingress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"job_id\": \"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaab\"\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
