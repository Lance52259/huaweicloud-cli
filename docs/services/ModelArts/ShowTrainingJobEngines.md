# ShowTrainingJobEngines

获取训练作业支持的AI预置框架。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-job-engines`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ModelArts ShowTrainingJobEngines --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    训练作业引擎规格总数。
  items.[N].engine_id
    string    引擎规格的ID。如“caffe-1.0.0-python2.7”。
  items.[N].engine_name
    string    引擎规格的名称。如“Caffe”。
  items.[N].engine_version
    string    引擎规格的版本。对一个引擎名称，有多个版本的引擎，如使用python2.7的"Caffe-1.0.0-python2.7"等。
  items.[N].v1_compatible
    boolean    是否为v1兼容模式。
  items.[N].run_user
    string    引擎默认启动用户uid。
  items.[N].image_info.cpu_image_url
    string    cpu规格下对应镜像。
  items.[N].image_info.gpu_image_url
    string    gpu[或者Ascend](tag:hc,hk,fcs_super)规格下对应镜像。
  items.[N].image_info.image_version
    string    镜像版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
