# ShowServiceSpecifications

查询支持的服务部署规格列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services/specifications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --infer_type
    optional    string    query    推理方式，枚举值如下：
    - real-time：在线服务，默认值
    - batch：批量服务
    - [edge: 边缘服务](tag:hc,hk)
  --is_personal_cluster
    optional    boolean    query    是否查询专属资源池支持的服务部署规格列表，默认为false。
  --limit
    optional    string    query    指定每一页返回的最大条目数，默认为1000。
  --offset
    optional    string    query    返回数据的起始偏移量，默认为0。
```

## 请求示例

1. 执行 `hcloud ModelArts ShowServiceSpecifications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ShowServiceSpecifications --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "infer_type": "value",
    "is_personal_cluster": true,
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud ModelArts ShowServiceSpecifications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    部署服务规格总数。
  count
    integer    当前列表的规格数量。
  specifications.[N].is_open
    boolean    是否开放此规格，默认是true；取值为false时，用户需要提工单申请才可使用此规格。
  specifications.[N].spec_status
    string    规格状态[，取值为：
    - normal：正常。
    - sellout：售罄，售罄时无法使用此规格部署服务](tag:hc,hk)。
  specifications.[N].specification
    string    规格的唯一标识。
  specifications.[N].billing_spec
    string    计费对应规格的唯一标识。
  specifications.[N].category
    string    规格类型。
  specifications.[N].cpu_info.arch
    string    架构类型。
  specifications.[N].cpu_info.cpu
    number    CPU核心数。
  specifications.[N].memory_info.unit
    string    单位。
  specifications.[N].memory_info.memory
    integer    内存大小。
  specifications.[N].gpu_info.brand
    string    品牌。
  specifications.[N].gpu_info.version
    string    卡类型。
  specifications.[N].gpu_info.unit
    string    单位。
  specifications.[N].gpu_info.memory
    integer    卡内存大小。
  specifications.[N].gpu_info.gpu
    number    GPU数。
  specifications.[N].npu_info.brand
    string    品牌。
  specifications.[N].npu_info.version
    string    卡类型。
  specifications.[N].npu_info.unit
    string    单位。
  specifications.[N].npu_info.memory
    integer    卡内存大小。
  specifications.[N].npu_info.npu
    integer    NPU数。
  specifications.[N].source_type
    string    此规格应用于模型的类型，取值为空或auto，默认为空，代表是用户自己产生的模型；取值为auto时，代表是自动学习训练的模型，计费方式有差别。
  specifications.[N].is_free
    boolean    当前规格是否是免费规格，“true”表示是免费规格。
  specifications.[N].over_quota
    boolean    当前规格是否超过可用配额，“true”表示超过可用配额。
  specifications.[N].extend_params
    integer    计费因子。
  specifications.[N].display_en
    string    规格的英文描述。
  specifications.[N].display_cn
    string    规格[的中文](tag:hc,hk)描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "specifications": [
    {
      "billing_spec": "modelarts.vm.cpu.2u",
      "category": "CPU",
      "cpu_info": {
        "arch": "x86",
        "cpu": 2
      },
      "display_cn": "CPU: 2 Core 8 GiB",
      "display_en": "CPU: 2 vCPUs | 8 GiB",
      "extend_params": 1,
      "gpu_info": {
        "gpu": 0,
        "memory": 0,
        "unit": "MB"
      },
      "is_free": false,
      "is_open": true,
      "memory_info": {
        "memory": 8,
        "unit": "GB"
      },
      "npu_info": {
        "memory": 0,
        "npu": 0,
        "unit": "MB"
      },
      "over_quota": false,
      "spec_status": "normal",
      "specification": "modelarts.vm.cpu.2u"
    },
    {
      "billing_spec": "modelarts.vm.gpu.pnt004",
      "category": "GPU",
      "cpu_info": {
        "arch": "x86",
        "cpu": 8
      },
      "display_cn": "CPU：8 Core 32 GiB GPU：1 * Pnt004",
      "display_en": "CPU: 8 vCPUs | 32 GiB GPU：Pnt004",
      "extend_params": 1,
      "gpu_info": {
        "brand": "NVIDIA",
        "gpu": 1,
        "memory": 16,
        "unit": "GB",
        "version": "Pnt004"
      },
      "is_free": false,
      "is_open": true,
      "memory_info": {
        "memory": 32,
        "unit": "GB"
      },
      "npu_info": {
        "memory": 0,
        "npu": 0,
        "unit": "MB"
      },
      "over_quota": false,
      "spec_status": "normal",
      "specification": "modelarts.vm.gpu.pnt004"
    },
    {
      "billing_spec": "modelarts.vm.ai1.snt3",
      "category": "NPU",
      "cpu_info": {
        "arch": "x86",
        "cpu": 2
      },
      "display_cn": "CPU：2 Core 8 GiB Ascend: 1 * Ascend snt3",
      "display_en": "CPU: 2 vCPUs | 8 GiB Ascend: 1 x Ascend snt3",
      "extend_params": 1,
      "gpu_info": {
        "gpu": 0,
        "memory": 0,
        "unit": "MB"
      },
      "is_free": false,
      "is_open": false,
      "memory_info": {
        "memory": 8,
        "unit": "GB"
      },
      "npu_info": {
        "brand": "Ascend",
        "memory": 8,
        "npu": 1,
        "unit": "GB",
        "version": "Snt3"
      },
      "over_quota": false,
      "spec_status": "normal",
      "specification": "modelarts.vm.ai1.snt3"
    }
  ],
  "total_count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
