# ShowModelEngineAndRuntime

查询模型AI引擎以及runtime。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/models/ai-engine-runtimes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    每页显示的条目数量。
  --offset
    optional    string    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
```

## 请求示例

```bash
hcloud ModelArts ShowModelEngineAndRuntime --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    不分页的情况下符合查询条件的总数量。
  total_count
    integer    当前查询结果的数量，不设置offset、limit查询参数时，count与total相同。
  engine_runtimes.[N].ai_engine
    string    AI引擎类型，目前共有以下几种类型：
    - TensorFlow
    - PyTorch
    - MindSpore
    - XGBoost
    - Scikit_Learn
    - Spark_MLlib
  engine_runtimes.[N].runtimes.[N]
    array<string>    运行镜像，如pytorch_1.8.0-cuda_10.2-py_3.7-ubuntu_18.04-x86_64
  engine_runtimes.[N].request_mode.[N]
    array<string>    请求模式，AI引擎支持部署为同步在线服务或异步在线服务。
    - sync：同步在线服务
    - async：异步在线服务
  engine_runtimes.[N].accelerators.[N].type
    string    加速卡类型，目前共三种：
    - npu
    - gpu
    - none
  engine_runtimes.[N].accelerators.[N].name
    string    加速卡名称，如SNT9B。
  engine_runtimes.[N].accelerators.[N].cuda_version
    string    cuda驱动版本。
  engine_runtimes.[N].accelerators.[N].driver_version_section
    string    驱动版本集合。
  engine_runtimes.[N].arch.[N]
    array<string>    AI引擎架构，目前共两种：
    - x86_64
    - aarch64
  engine_runtimes.[N].status_list.[N]
    array<string>    AI引擎状态，目前共三种：
    - normal  (正常)
    - deleted (已下线)
    - deleting (下线中)
  engine_runtimes.[N].image_source.[N]
    array<string>    镜像来源，目前共两种：
    - base_image (基础镜像)
    - uniform_image (统一镜像)
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
