# ShowModelEngineAndRuntime

This API is used to obtain the AI engine and runtime of models.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/models/ai-engine-runtimes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    Number of items displayed on each page
  --offset
    optional    string    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

```bash
hcloud ModelArts ShowModelEngineAndRuntime --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of records that meet the search criteria when no pagination is performed
  total_count
    integer    Number of records in the query result. If **offset** and **limit** are not configured, the values of **count** and **total** are the same.
  engine_runtimes.[N].ai_engine
    string    AI engine type. The options are as follows:
    - **TensorFlow**
    - **PyTorch**
    - **MindSpore**
    - **XGBoost**
    - **Scikit_Learn**
    - **Spark_MLlib**
  engine_runtimes.[N].runtimes.[N]
    array<string>    Runtime image, for example, **pytorch_1.8.0-cuda_10.2-py_3.7-ubuntu_18.04-x86_64**
  engine_runtimes.[N].request_mode.[N]
    array<string>    Request mode. The AI engine supports synchronous or asynchronous real-time services.
    - **sync**: synchronous real-time service
    - **async**: asynchronous real-time service
  engine_runtimes.[N].accelerators.[N].type
    string    Accelerator card type. The options are as follows:
    - **npu**
    - **gpu**
    - **none**
  engine_runtimes.[N].accelerators.[N].name
    string    Accelerator card name, for example, **SNT9B**.
  engine_runtimes.[N].accelerators.[N].cuda_version
    string    CUDA driver version.
  engine_runtimes.[N].accelerators.[N].driver_version_section
    string    Driver version set.
  engine_runtimes.[N].arch.[N]
    array<string>    AI engine architecture. The options are as follows:
    - **x86_64**
    - **aarch64**
  engine_runtimes.[N].status_list.[N]
    array<string>    AI engine status. The options are as follows:
    - **normal**: The AI engine is normal.
    - **deleted**: The AI engine is deleted.
    - **deleting**: The AI engine is being deleted.
  engine_runtimes.[N].image_source.[N]
    array<string>    Image source. The options are as follows:
    - **base_image**
    - **uniform_image**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 4,
  "engine_runtimes": [
    {
      "accelerators": [
        {
          "type": "none"
        },
        {
          "cuda_version": "cuda 10.2",
          "type": "gpu"
        },
        {
          "type": "none"
        },
        {
          "cuda_version": "cuda 10.2",
          "type": "gpu"
        },
        {
          "type": "none"
        },
        {
          "cuda_version": "cuda 10.2",
          "type": "gpu"
        },
        {
          "cuda_version": "cuda 10.2",
          "type": "gpu"
        },
        {
          "type": "none"
        },
        {
          "type": "none"
        },
        {
          "type": "none"
        }
      ],
      "ai_engine": "TensorFlow",
      "arch": [
        "x86_64",
        "x86_64",
        "x86_64",
        "x86_64",
        "x86_64",
        "x86_64",
        "x86_64",
        "x86_64",
        "x86_64",
        "x86_64"
      ],
      "image_source": [
        "base_image",
        "base_image",
        "base_image",
        "base_image",
        "base_image",
        "base_image",
        "base_image",
        "uniform_image",
        "uniform_image",
        "uniform_image"
      ],
      "request_mode": [
        "sync",
        "sync",
        "sync",
        "sync",
        "sync",
        "sync",
        "async",
        "sync",
        "sync",
        "sync"
      ],
      "runtimes": [
        "tf1.13-python3.6-cpu",
        "tf1.13-python3.6-gpu",
        "tf1.13-python3.7-cpu",
        "tf1.13-python3.7-gpu",
        "python3.6",
        "tf1.13-python3.7-aiflow-gpu",
        "tf1.13-python3.7-gpu-async",
        "tensorflow_2.1.0-cuda_10.1-py_3.7-ubuntu_18.04-x86_64",
        "tensorflow_2.6.0-cuda_11.2-py_3.7-ubuntu_18.04-x86_64",
        "tensorflow_1.15.5-cuda_11.4-py_3.8-ubuntu_20.04-x86_64"
      ],
      "status_list": [
        "normal",
        "normal",
        "normal",
        "normal",
        "normal",
        "normal",
        "normal",
        "normal",
        "normal",
        "normal"
      ]
    },
    {
      "accelerators": [
        {
          "type": "none"
        },
        {
          "type": "none"
        },
        {
          "type": "none"
        },
        {
          "driver_version_section": "C8x",
          "name": "SNT9",
          "type": "npu"
        },
        {
          "type": "none"
        },
        {
          "type": "none"
        }
      ],
      "ai_engine": "PyTorch",
      "arch": [
        "x86_64",
        "x86_64",
        "x86_64",
        "aarch64",
        "x86_64",
        "x86_64"
      ],
      "image_source": [
        "base_image",
        "base_image",
        "base_image",
        "uniform_image",
        "uniform_image",
        "uniform_image"
      ],
      "request_mode": [
        "sync",
        "sync",
        "sync",
        "sync",
        "sync",
        "sync"
      ],
      "runtimes": [
        "python3.6",
        "python3.7",
        "pytorch1.4-python3.7",
        "pytorch_1.11.0-cann_7.0.1-py_3.9-euler_2.10.7-aarch64-snt9b",
        "pytorch_1.8.0-cuda_10.2-py_3.7-ubuntu_18.04-x86_64",
        "pytorch_1.8.2-cuda_11.1-py_3.7-ubuntu_18.04-x86_64"
      ],
      "status_list": [
        "normal",
        "normal",
        "normal",
        "normal",
        "normal",
        "normal"
      ]
    },
    {
      "accelerators": [
        {
          "type": "none"
        },
        {
          "type": "none"
        },
        {
          "type": "none"
        }
      ],
      "ai_engine": "MindSpore",
      "arch": [
        "x86_64",
        "x86_64",
        "x86_64"
      ],
      "image_source": [
        "uniform_image",
        "uniform_image",
        "uniform_image"
      ],
      "request_mode": [
        "sync",
        "sync",
        "sync"
      ],
      "runtimes": [
        "mindspore_1.9.0-cann_6.0.1-py_3.7-euler_2.9.9-x86_64-snt3p-300i",
        "mindspore_1.7.0-cuda_10.1-py_3.7-ubuntu_18.04-x86_64",
        "mindspore_1.2.0-py_3.7-cuda_10.1-ubuntu_18.04-x86_64"
      ],
      "status_list": [
        "normal",
        "normal",
        "normal"
      ]
    },
    {
      "accelerators": [],
      "ai_engine": "Custom",
      "arch": [],
      "image_source": [],
      "request_mode": [],
      "runtimes": [],
      "status_list": []
    }
  ],
  "total_count": 4
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
