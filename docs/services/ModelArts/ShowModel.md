# ShowModel

查询AI应用详情，根据AI应用ID查询AI应用的详细信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/models/{{model_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --model_id
    required    string    path    模型ID，在创建AI应用时即可在返回体中获取，也可通过查询AI应用列表接口获取当前用户拥有的AI应用，其中model_id字段即为模型ID。
```

## 请求示例

```bash
hcloud ModelArts ShowModel --cli-profile=profileName --project_id=value --model_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  model_version
    string    模型版本。
  source_job_version
    string    来源训练作业的版本。
  source_location
    string    模型所在的OBS路径或SWR镜像的模板地址。
  source_job_id
    string    来源训练作业的ID。
  source_copy
    string    镜像复制开关，仅当“model_type”为“Image”时有效。
    - true：默认值，复制镜像模式，无法极速创建AI应用，SWR源目录中的镜像更改或删除不影响服务部署。
    - false：不复制镜像模式，可极速创建AI应用，更改或删除SWR源目录中的镜像会影响服务部署。
  description
    string    模型描述信息。
  project
    string    模型所属租户的项目ID。
  workspace_id
    string    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
  model_algorithm
    string    模型算法类型，如predict_analysis、object_detection、image_classification。
  model_name
    string    模型名称。
  tenant
    string    模型所属租户的账号id。
  model_docs.[N].doc_url
    string    文档http(s)链接。
  model_docs.[N].doc_name
    string    文档名称，支持1-48位可见字符[（含中文），只能以英文大小写字母或者中文字符开头，名称可以包含字母、中文、数字、中划线、下划线](tag:hc,hk)。
  owner
    string    模型所属租户的用户id。
  execution_code
    string    执行代码存放的OBS地址，名称固定为“customize_service.py”。
  schema_doc
    string    模型schema文档的下载地址。
  image_address
    string    模型打包后的镜像地址。
  output_params.[N].protocol
    string    请求协议，如http。
  output_params.[N].url
    string    API代表的URL路径。
  output_params.[N].min
    number    表示数值类型参数的最小值。
  output_params.[N].method
    string    请求方法，如post。
  output_params.[N].max
    number    表示数值类型参数的最大值。
  output_params.[N].param_desc
    string    参数描述。
  output_params.[N].param_name
    string    参数名称。
  output_params.[N].param_type
    string    参数类型。
  health.protocol
    string    健康检查接口请求协议，当前仅支持http。
  health.initial_delay_seconds
    string    实例启动后，延迟initial_delay_seconds秒再执行健康检查。
  health.timeout_seconds
    string    健康检查超时时间。
  health.url
    string    健康检查接口路径。
  runtime
    string    模型运行时环境。
  model_metrics
    string    模型精度信息。
  source_type
    string    模型来源的类型，仅当模型为自动学习部署过来时有值，取值为auto。
  model_type
    string    模型类型，取值为TensorFlow/Image/PyTorch/Template/MindSpore。
  model_id
    string    模型ID。
  dependencies.[N].installer
    string    安装方式，当前只支持pip。
  dependencies.[N].packages.[N].package_version
    string    依赖包版本。不填时默认安装最新版本。[不能含有中文及特殊字符&!'"<>=。](tag:hc,hk)
  dependencies.[N].packages.[N].package_name
    string    依赖包名称。请确保包名正确且存在。[不能含有中文及特殊字符&!'"<>=。](tag:hc,hk)
  dependencies.[N].packages.[N].restraint
    string    版本限制条件，当且仅当package_version存在时必填，取值包含：
    - EXACT：和指定的版本完全一致。
    - ATLEAST：不低于指定的版本。
    - ATMOST：不高于指定的版本。
  model_size
    integer    模型大小，单位为字节数。
  model_status
    string    模型状态。
  apis
    string    模型所有的apis入参出参信息（从模型预览中获取）。
  model_source
    string    模型来源。
    - auto：自动学习
    - algos：预置算法
    - custom：自定义
  tunable
    boolean    标识模型是否支持二次调优。
    - true：支持
    - false：不支持
  market_flag
    boolean    标识模型是否来自市场。
    - true：来自市场
    - false：不来自市场
  publishable_flag
    boolean    标识模型是否可发布至市场。
    - true：可以发布至市场
    - false：不可以发布至市场
  model_labels.[N]
    array<string>    模型标签数组。
  labels_map.{*}
    string    模型标签Map，key固定为labels，value为模型标签数组。
  install_type.[N]
    array<string>    支持部署服务类型。
  config
    string    模型配置参数。包括health，readiness_health，startup_health等探针配置
  specification.min_cpu
    string    最小CPU规格。
  specification.min_gpu
    string    最小GPU规格。
  specification.min_memory
    string    最小内存。
  specification.min_ascend
    string    最小Ascend规格。
  input_params.[N].protocol
    string    请求协议，如http。
  input_params.[N].url
    string    API代表的URL路径。
  input_params.[N].min
    number    表示数值类型参数的最小值。
  input_params.[N].method
    string    请求方法，如post。
  input_params.[N].max
    number    表示数值类型参数的最大值。
  input_params.[N].param_desc
    string    参数描述。
  input_params.[N].param_name
    string    参数名称。
  input_params.[N].param_type
    string    参数类型。
  create_at
    integer    模型创建时间，距“1970.1.1 0:0:0 UTC”毫秒数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": "[{\"protocol\":\"http\",\"method\":\"post\",\"url\":\"/\",\"input_params\":{\"type\":\"object\",\"properties\":{\"data\":{\"type\":\"object\",\"properties\":{\"req_data\":{\"items\":[{\"type\":\"object\",\"properties\":{}}],\"type\":\"array\"}}}}},\"output_params\":{\"type\":\"object\",\"properties\":{\"data\":{\"type\":\"object\",\"properties\":{\"resp_data\":{\"type\":\"array\",\"items\":[{\"type\":\"object\",\"properties\":{}}]}}}}}}]",
  "config": "{\"model_algorithm\":\"image_classification\",\"model_source\":\"auto\",\"tunable\":false,\"downloadable_flag\":true,\"algorithm\":\"resnet_v2_50,mobilenet_v1\",\"metrics\":{\"f1\":0.912078373015873,\"recall\":0.9125,\"precision\":0.9340277777777778,\"accuracy\":0.263250724969475},\"model_type\":\"TensorFlow\",\"runtime\":\"tf1.13-python3.6-cpu\",\"apis\":[{\"protocol\":\"https\",\"url\":\"/\",\"method\":\"post\",\"request\":{\"data\":{\"type\":\"object\",\"properties\":{\"images\":{\"type\":\"file\"}}},\"Content-type\":\"multipart/form-data\"},\"response\":{\"data\":{\"type\":\"object\",\"required\":[\"predicted_label\",\"scores\"],\"properties\":{\"predicted_label\":{\"type\":\"string\"},\"scores\":{\"type\":\"array\",\"items\":{\"type\":\"array\",\"minItems\":2,\"maxItems\":2,\"items\":[{\"type\":\"string\"},{\"type\":\"number\"}]}}}},\"Content-type\":\"multipart/form-data\"}}],\"dependencies\":[{\"installer\":\"pip\",\"packages\":[{\"package_name\":\"numpy\",\"package_version\":\"1.17.0\",\"restraint\":\"EXACT\"},{\"package_name\":\"h5py\",\"package_version\":\"2.8.0\",\"restraint\":\"EXACT\"},{\"package_name\":\"Pillow\",\"package_version\":\"5.2.0\",\"restraint\":\"EXACT\"},{\"package_name\":\"scipy\",\"package_version\":\"1.2.1\",\"restraint\":\"EXACT\"},{\"package_name\":\"resampy\",\"package_version\":\"0.2.1\",\"restraint\":\"EXACT\"},{\"package_name\":\"scikit-learn\",\"package_version\":\"0.19.1\",\"restraint\":\"EXACT\"}]}],\"health\":{\"check_method\":\"HTTP\",\"protocol\":\"http\",\"url\":\"/health\",\"period_seconds\":\"5\",\"failure_threshold\":\"10\",\"initial_delay_seconds\":\"12\"},\"readiness_health\":{\"check_method\":\"HTTP\",\"protocol\":\"http\",\"url\":\"/readiness_health\",\"period_seconds\":\"5\",\"failure_threshold\":\"20\",\"initial_delay_seconds\":\"12\"},\"startup_health\":{\"check_method\":\"HTTP\",\"protocol\":\"http\",\"url\":\"/startup_health\",\"period_seconds\":\"5\",\"failure_threshold\":\"10\",\"initial_delay_seconds\":\"12\"}}",
  "dependencies": [
    {
      "installer": "pip",
      "packages": [
        {
          "package_name": "pkg1",
          "package_version": "1.0.1",
          "restraint": "ATLEAST"
        }
      ]
    }
  ],
  "execution_code": "https://testmodel.obs.xxxxx.com/customize_service.py",
  "image_address": "100.125.5.235:20202/models/10eb0091-887f-4839-9929-cbc884f1e20e:1.0.0",
  "input_params": [
    {
      "method": "post",
      "param_desc": "{\"type\":\"object\",\"properties\":{\"req_data\":{\"items\":[{\"type\":\"object\",\"properties\":{}}],\"type\":\"array\"}}}",
      "param_name": "data",
      "param_type": "object",
      "protocol": "http",
      "url": "/"
    }
  ],
  "install_type": [
    "realtime",
    "batch",
    "edge"
  ],
  "labels_map": {
    "labels": []
  },
  "model_id": "10eb0091-887f-4839-9929-cbc884f1e20e",
  "model_labels": [],
  "model_metrics": "{\"f1\":0.52381,\"recall\":0.666667,\"precision\":0.466667,\"accuracy\":0.625}",
  "model_name": "mnist",
  "model_size": 5633481,
  "model_status": "published",
  "model_type": "TensorFlow",
  "model_version": "1.0.0",
  "output_params": [
    {
      "method": "post",
      "param_desc": "{\"type\":\"object\",\"properties\":{\"resp_data\":{\"type\":\"array\",\"items\":[{\"type\":\"object\",\"properties\":{}}]}}}",
      "param_name": "data",
      "param_type": "object",
      "protocol": "http",
      "url": "/"
    }
  ],
  "owner": "6d28e85aa78b4e1a9b4bd83501bcd4a1",
  "project": "d04c10db1f264cfeb1966deff1a3527c",
  "runtime": "python2.7",
  "source_location": "https://models.obs.xxxxx.com/mnist",
  "specification": {},
  "tenant": "6d28e85aa78b4e1a9b4bd83501bcd4a1",
  "workspace_id": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
