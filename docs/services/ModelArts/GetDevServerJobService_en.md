# GetDevServerJobService

This API is used to obtain Lite Server deployment service details based on the service ID. It is used when you need to view the details of a deployed service, such as the status and APIs of the service. Before using this API, ensure that you have the permission to view services. After the query, the API returns the details of the deployed service, including the name, status, description, used model, and instance details. If you do not have the required permission or the ID does not exist, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/jobs/services/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: ID of the deployed service.
    **Constraints**: The value can contain letters, digits, and hyphens (-).
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts GetDevServerJobService --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**: ID of the deployed service.
    **Range**: N/A.
  name
    string    **Definition**: Name of the deployed service.
    **Range**: N/A.
  status
    string    **Definition**: Status of the deployed instance.
    **Range**: **CREATING**, **RUNNING**, **FAILED**, **DELETED**, or **ERROR**.
  spec.{*}
    string    **Definition**: Feature parameter of the deployed service.
    **Range**: N/A.
  instances.[N].id
    string    **Definition**: ID of the deployed instance.
    **Range**: N/A.
  instances.[N].status
    string    **Definition**: Status of the deployed instance.
    **Range**: **CREATING**, **RUNNING**, **FAILED**, **DELETED**, or **ERROR**.
  instances.[N].endpoints
    string    **Definition**: Call method information.
    **Range**: N/A.
  model.name
    string    **Definition**: Model name.
    **Range**: N/A.
  model.url
    string    **Definition**: OBS path of the model.
    **Range**: N/A.
  model.quant_type
    string    **Description**: Quantization data type.
    **Range**: **w8A8** and **fp16**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "da126646-035a-4c74-a4ff-5ef77bbb2881",
  "instances": [
    {
      "endpoints": "api:http://192.168.0.37:8080/v1/chat/completions,open_web_ui:http://192.168.0.37:30000",
      "id": "da126646-0576-4a7d-8957-462bb8687e10",
      "status": "CREATING"
    }
  ],
  "model": {
    "name": "DeepSeek-R1",
    "quant_type": "w8a8",
    "url": "https://models-jl.obs.cn-north-7.ulanqab.huawei.com/DeepSeek-R1-w8a8-vllm-fusion"
  },
  "name": "k8s_SERVICE_DEPLOY",
  "spec": {
    "deploy_openwebui": "false",
    "instance_num": "1",
    "model_name": "DeepSeek-V3",
    "mount_path": "/mnt/aiserver/model",
    "sfs_turbo_id": ""
  },
  "status": "CREATING"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
