# ParseMultiCloudClusterConfig

This API is used to parse the configuration file of a multi-cloud cluster.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/kubernetes/multi-cloud/config-analyze`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --kube_config
    required    string    body    kubeconfig file
```

## Examples

```bash
hcloud HSS ParseMultiCloudClusterConfig --cli-profile=profileName --project_id=value --kube_config=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total clusters
  data_list.[N].address
    string    IP address of an API server
  data_list.[N].certificate_expiration_date
    integer    End time of the certificate validity period
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "address": "https://lb.kubesphere.local:6443",
      "certificate_expiration_date": 1814079244623
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
