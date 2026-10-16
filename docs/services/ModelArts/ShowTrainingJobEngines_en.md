# ShowTrainingJobEngines

This API is used to obtain the preset AI frameworks supported by a training job.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-job-engines`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ModelArts ShowTrainingJobEngines --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of training job engines.
  items.[N].engine_id
    string    Engine ID, for example, **caffe-1.0.0-python2.7**.
  items.[N].engine_name
    string    Engine name, for example, **Caffe**.
  items.[N].engine_version
    string    Engine version. Engines with the same name have multiple versions, for example, **Caffe-1.0.0-python2.7** of Python 2.7.
  items.[N].v1_compatible
    boolean    Whether the v1 compatibility mode is used.
  items.[N].run_user
    string    User UID started by default by the engine.
  items.[N].image_info.cpu_image_url
    string    Image with the matched CPU specifications.
  items.[N].image_info.gpu_image_url
    string    Image with the matched GPU[ or Ascend](tag:hc,hk,fcs_super) flavors
  items.[N].image_info.image_version
    string    Image version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "engine_id": "caffe-1.0.0-python2.7",
      "engine_name": "Caffe",
      "engine_version": "caffe-1.0.0-python2.7",
      "image_info": {
        "cpu_image_url": "modelarts-job-dev-image/caffe1-cpu-cp27:1.0.0",
        "gpu_image_url": "modelarts-job-dev-image/caffe1-gpu-cuda8-cp27:1.0.0",
        "image_version": "3.1.0"
      },
      "run_user": "",
      "v1_compatible": true
    },
    {
      "engine_id": "horovod-cp36-tf-1.16.2",
      "engine_name": "Horovod",
      "engine_version": "0.16.2-TF-1.13.1-python3.6",
      "image_info": {
        "cpu_image_url": "modelarts-job-dev-image/tensorflow-gpu-cuda10-cp36-horovod0162:1.13.1",
        "gpu_image_url": "modelarts-job-dev-image/tensorflow-gpu-cuda10-cp36-horovod0162:1.13.1",
        "image_version": "3.2.1"
      },
      "run_user": "",
      "v1_compatible": true
    },
    {
      "engine_id": "horovod_0.20.0-tensorflow_2.1.0-cuda_10.1-py_3.7-ubuntu_18.04-x86_64",
      "engine_name": "Horovod",
      "engine_version": "horovod_0.20.0-tensorflow_2.1.0-cuda_10.1-py_3.7-ubuntu_18.04-x86_64",
      "image_info": {
        "cpu_image_url": "aip/horovod_tensorflow:train",
        "gpu_image_url": "aip/horovod_tensorflow:train",
        "image_version": "horovod_0.20.0-tensorflow_2.1.0-cuda_10.1-py_3.7-ubuntu_18.04-x86_64-20210912152543-1e0838d"
      },
      "run_user": "1102",
      "v1_compatible": false
    },
    "......",
    {
      "engine_id": "tensorflow_2.1.0-cuda_10.1-py_3.7-ubuntu_18.04-x86_64",
      "engine_name": "TensorFlow",
      "engine_version": "tensorflow_2.1.0-cuda_10.1-py_3.7-ubuntu_18.04-x86_64",
      "image_info": {
        "cpu_image_url": "aip/tensorflow_2_1:train",
        "gpu_image_url": "aip/tensorflow_2_1:train",
        "image_version": "tensorflow_2.1.0-cuda_10.1-py_3.7-ubuntu_18.04-x86_64-20210912152543-1e0838d"
      },
      "run_user": "1102",
      "v1_compatible": false
    },
    {
      "engine_id": "xgboost-sklearn-python3.6",
      "engine_name": "XGBoost-Sklearn",
      "engine_version": "XGBoost-0.80-Sklearn-0.18.1-python3.6",
      "image_info": {
        "cpu_image_url": "modelarts-job-dev-image/python-train-py36:secure",
        "gpu_image_url": "",
        "image_version": "2.0.10-20211101113705"
      },
      "run_user": "",
      "v1_compatible": true
    }
  ],
  "total": 20
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
