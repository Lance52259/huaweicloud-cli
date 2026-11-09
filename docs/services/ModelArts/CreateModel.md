# CreateModel

导入元模型创建AI应用。
执行代码、模型需先上传至OBS（训练作业生成的模型已默认存储到OBS）。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/models`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --model_name
    required    string    body    模型名称，支持1-64位可见字符[（含中文），名称可以包含字母、中文、数字、中划线、下划线](tag:hc,hk)。**公共参数**
  --model_type
    required    string    body    模型类型，取值为TensorFlow/Image/PyTorch/Template/MindSpore，从配置文件读取。**公共参数**
  --model_version
    required    string    body    模型版本，格式需为“数值.数值.数值”，其中数值为1-2位正整数, 注意：版本不可以出现例如01.01.01等以0开头的版本号形式。**公共参数**
  --source_location
    required    string    body    模型所在的OBS路径或SWR镜像地址。
  --apis.[N].input_params.properties
    optional    object    body    JSON Schema中表示对象元素的properties字段，可在其中定义参数，包括参数名及其类型。
  --apis.[N].input_params.type
    optional    string    body    JSON Schema中表示类型的字段，可选object。
  --apis.[N].method
    optional    string    body    请求方法，可选post、get。
  --apis.[N].output_params.properties
    optional    object    body    JSON Schema中表示对象元素的properties字段，可在其中定义参数，包括参数名及其类型。
  --apis.[N].output_params.type
    optional    string    body    JSON Schema中表示类型的字段，可选object。
  --apis.[N].protocol
    optional    string    body    请求协议，可选HTTP和HTTPS。
  --apis.[N].url
    optional    string    body    推理请求URL路径
  --dependencies.[N].installer
    optional    string    body    安装方式，当前只支持pip。
  --dependencies.[N].packages.[N].package_name
    optional    string    body    依赖包名称。请确保包名正确且存在。[不能含有中文及特殊字符&!'"<>=。](tag:hc,hk)
  --dependencies.[N].packages.[N].package_version
    optional    string    body    依赖包版本。不填时默认安装最新版本。[不能含有中文及特殊字符&!'"<>=。](tag:hc,hk)
  --dependencies.[N].packages.[N].restraint
    optional    string    body    版本限制条件，当且仅当package_version存在时必填，取值包含：
    - EXACT：和指定的版本完全一致。
    - ATLEAST：不低于指定的版本。
    - ATMOST：不高于指定的版本。
  --description
    optional    string    body    模型备注信息，1-100位长度，不能包含&!'"<>=。**公共参数**
  --execution_code
    optional    string    body    执行代码存放的OBS地址，默认值为空，名称固定为“customize_service.py”。推理代码文件需存放在模型“model”目录。该字段不需要填，系统也能自动识别出model目录下的推理代码。**公共参数**
  --initial_config
    optional    string    body    模型配置文件转成的字符串。建议通过配置文件initial_config来提供“apis”、“dependencies”、“input_params”、“output_params”、"health"、"readiness_health"、"startup_health"等字段的信息。**非模板参数**
  --input_params.[N].max
    optional    number    body    参数的最大值。当param_type为int或float时可选填，默认为空。
  --input_params.[N].method
    optional    string    body    请求方法，可选“post”、“get”。
  --input_params.[N].min
    optional    number    body    参数的最小值。当param_type为int或float时可选填，默认为空。
  --input_params.[N].param_desc
    optional    string    body    参数描述，建议长度设置不超过100个字符，默认为空。
  --input_params.[N].param_name
    optional    string    body    参数名，建议长度设置不超过64个字符。
  --input_params.[N].param_type
    optional    string    body    参数类型，取值可选int/string/float/timestamp/date/file。
  --input_params.[N].protocol
    optional    string    body    请求协议，可选HTTP和HTTPS。
  --input_params.[N].url
    optional    string    body    api代表的url路径。
  --install_type.[N]
    optional    array<string>    body    部署类型，只支持小写。可选real-time、[edge、](tag:hc,hk)batch，默认为["real-time"[,"edge"](tag:hc,hk),"batch"]。
  --model_algorithm
    optional    string    body    模型算法，从配置文件读取，可不填。如：“predict_analysis”、“object_detection ”、“image_classification”。**非模板参数**
  --model_docs.[N].doc_name
    optional    string    body    文档名称，支持1-48位可见字符[（含中文），只能以英文大小写字母或者中文字符开头，名称可以包含字母、中文、数字、中划线、下划线](tag:hc,hk)。
  --model_docs.[N].doc_url
    optional    string    body    文档http(s)链接。
  --model_metrics
    optional    string    body    模型精度信息，从配置文件读取，可不填。**非模板参数**
  --output_params.[N].max
    optional    number    body    参数的最大值。当param_type为int或float时可选填，默认为空。
  --output_params.[N].method
    optional    string    body    请求方法，可选“post”、“get”。
  --output_params.[N].min
    optional    number    body    参数的最小值。当param_type为int或float时可选填，默认为空。
  --output_params.[N].param_desc
    optional    string    body    参数描述，建议长度设置不超过100个字符，默认为空。
  --output_params.[N].param_name
    optional    string    body    参数名，建议长度设置不超过64个字符。
  --output_params.[N].param_type
    optional    string    body    参数类型，取值可选int/string/float/timestamp/date/file。
  --output_params.[N].protocol
    optional    string    body    请求协议，可选HTTP和HTTPS。
  --output_params.[N].url
    optional    string    body    api代表的url路径。
  --runtime
    optional    string    body    模型运行时环境，runtime可选值与model_type相关，详细见[[推理支持的常用引擎及其Runtime](https://support.huaweicloud.com/usermanual-standard-modelarts/inference-modelarts-0003.html#section2)](tag:hc)[[推理支持的常用引擎及其Runtime](https://support.huaweicloud.com/intl/zh-cn/inference-modelarts/inference-modelarts-0003.html#section3)](tag:hk)。
  --source_copy
    optional    string    body    镜像复制开关，仅当“model_type”为“Image”时有效。
    
    取值范围：
    
    - true：默认值，复制镜像模式，无法极速创建AI应用，SWR源目录中的镜像更改或删除不影响服务部署。
    - false：不复制镜像模式，可极速创建AI应用，更改或删除SWR源目录中的镜像会影响服务部署。
  --source_job_id
    optional    string    body    来源训练作业的ID，模型是从训练作业产生的可填写，用于溯源；如模型是从第三方元模型导入，则为空。默认值为空。**非模板参数**
  --source_job_version
    optional    string    body    来源训练作业的版本，模型是从训练作业产生的可填写，用于溯源；如模型是从第三方元模型导入，则为空。默认值为空。**非模板参数**
  --source_type
    optional    string    body    模型来源的类型，当前仅可取值“auto”，用于区分通过自动学习部署过来的模型(不提供模型下载功能)；用户通过训练作业和其他方式部署的模型不设置此值。默认值为空。**非模板参数**
  --template.infer_format
    optional    string    body    输入输出模式id，提供时覆盖模板中的内置输入输出模式。
  --template.template_id
    optional    string    body    所使用的模板id，模板中会内置一个输入输出模式。
  --template.template_inputs.[N].input
    optional    string    body    模板输入路径，可以是obs文件路径，obs目录路径，使用多输入项的模板创建模型时，如果模板定义的目标路径input_properties是一样的，则此处输入的obs目录或者obs文件不能重名，否则会覆盖。
  --template.template_inputs.[N].input_id
    optional    string    body    输入项id，从模板详情中获取。
  --workspace_id
    optional    string    body    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateModel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apis": [
      {
        "input_params": {
          "properties": {
            "images": {
              "type": "file"
            }
          },
          "type": "object"
        },
        "method": "post",
        "output_params": {
          "properties": {
            "images": {
              "type": "file"
            }
          },
          "type": "object"
        },
        "protocol": "string",
        "url": "string"
      }
    ],
    "dependencies": [
      {
        "installer": "pip",
        "packages": [
          {
            "package_name": "string",
            "package_version": "string",
            "restraint": "EXACT"
          }
        ]
      }
    ],
    "description": "string",
    "execution_code": "string",
    "initial_config": "string",
    "input_params": [
      {
        "max": 0,
        "method": "post",
        "min": 0,
        "param_desc": "string",
        "param_name": "string",
        "param_type": "int",
        "protocol": "string",
        "url": "string"
      }
    ],
    "install_type": [
      {}
    ],
    "model_algorithm": "string",
    "model_docs": [
      {
        "doc_name": "使用样例",
        "doc_url": "http://some_safe_host"
      }
    ],
    "model_metrics": "string",
    "model_name": "string",
    "model_type": "TensorFlow",
    "model_version": "string",
    "output_params": [
      {
        "max": 0,
        "method": "post",
        "min": 0,
        "param_desc": "string",
        "param_name": "string",
        "param_type": "int",
        "protocol": "string",
        "url": "string"
      }
    ],
    "runtime": "python2.7",
    "source_copy": "string",
    "source_job_id": "string",
    "source_job_version": "string",
    "source_location": "string",
    "source_type": "auto",
    "template": {
      "infer_format": "string",
      "template_id": "string",
      "template_inputs": [
        {
          "input": "string",
          "input_id": "string"
        }
      ]
    },
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  model_id
    string    模型id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "model_id": "7feb7235-ed9c-48ae-9833-2876b2458445"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
