# ListImage

查询支持的镜像列表接口用于根据指定条件分页查询满足条件的所有镜像。该接口适用于以下场景：当用户需要查找特定镜像、管理镜像仓库或选择合适的镜像版本进行部署时，可通过此接口获取符合条件的镜像列表。使用该接口的前提条件是镜像仓库已存在且用户具有访问权限。查询操作完成后，将返回满足条件的镜像列表，包括镜像ID、名称、版本、类型、状态、大小和创建时间等详细信息。若镜像仓库不存在、用户无权限访问或查询条件有误，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：每一页显示的镜像实例数量。
    **约束限制**：不涉及。
    **取值范围**：正整数。
    **默认取值**：200。
  --name
    optional    string    query    **参数解释**：镜像名称。
    **约束限制**：不涉及。
    **取值范围**：长度限制为512个字符，支持小写字母、数字、中划线、下划线和点。
    **默认取值**：不涉及。
  --name_fuzzy_match
    optional    boolean    query    **参数解释**：镜像名称是否模糊匹配查询。
    **约束限制**：不涉及。
    **取值范围**：布尔类型：
    - true：支持模糊匹配查询。
    - false：不支持模糊匹配查询。
    
    **默认取值**：true。
  --namespace
    optional    string    query    **参数解释**：镜像所属组织，可以在SWR控制台“组织管理”创建和查看。
    **约束限制**：不涉及。
    **取值范围**：长度限制为64个字符，支持大小写字母、数字、中划线、下划线和点号，且必须是小写字母开头。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：分页记录的起始位置偏移量。
    **约束限制**：不涉及。
    **取值范围**：非负整数。
    **默认取值**：0。
  --service_type
    optional    string    query    **参数解释**：镜像支持服务类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - COMMON：通用镜像。
    - INFERENCE: 建议仅在推理部署场景使用。
    - TRAIN: 建议仅在训练任务场景使用。
    - DEV: 建议仅在开发调测场景使用。
    - UNKNOWN: 未明确设置的镜像支持的服务类型。
    
    **默认取值**：UNKNOWN。
  --show_name
    optional    string    query    **参数解释**：镜像展示name。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --show_tag
    optional    string    query    **参数解释**：镜像展示Tag。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --sort_dir
    optional    string    query    **参数解释**：实例排序方式。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - ASC：升序
    - DESC：降序
    
    **默认取值**：DESC。
  --sort_key
    optional    string    query    **参数解释**：排序的字段，多个字段使用(“,”)逗号分隔。
    **约束限制**：不涉及。
    **取值范围**：长度限制为128个字符，支持大小写字母、数字、中划线、下划线和逗号。
    **默认取值**：不涉及。
  --type
    optional    string    query    **参数解释**：镜像类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - BUILD_IN：系统内置镜像。
    - DEDICATED：用户保存的镜像。
    
    **默认取值**：BUILD_IN。
  --workspace_id
    optional    string    query    **参数解释**：工作空间ID。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **约束限制**：不涉及。
    **取值范围**：0或32位仅包含字符0-9或小写字母a-z的字符串。
    **默认取值**：0。
```

## 请求示例

1. 执行 `hcloud ModelArts ListImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "name_fuzzy_match": true,
    "namespace": "value",
    "offset": 1,
    "service_type": "value",
    "show_name": "value",
    "show_tag": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "type": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：正整数。
  data.[N].arch
    string    **参数解释**：该镜像所支持处理器架构类型。
    **取值范围**：枚举类型，取值如下：
    - X86_64：x86处理器架构。
    - AARCH64：ARM体系架构。
  data.[N].create_at
    integer    **参数解释**：镜像创建的时间，UTC毫秒。
    **取值范围**：不涉及。
  data.[N].description
    string    **参数解释**：该镜像所对应的描述信息，长度限制512个字符。
    **取值范围**：不涉及。
  data.[N].dev_services.[N]
    array<string>    **参数解释**：镜像支持的服务。元素为枚举类型，取值如下：
    - NOTEBOOK：镜像支持通过https协议访问Notebook。
    - SSH：镜像支持本地IDE通过SSH协议远程连接Notebook。
  data.[N].id
    string    **参数解释**：待创建Notebook实例的镜像，需要指定镜像ID，ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID）。预置镜像的ID参考[查询支持的镜像列表](ListImage.xml)获取。
    **取值范围**：不涉及。
  data.[N].name
    string    **参数解释**：镜像名称。
    **取值范围**：长度限制512个字符，支持小写字母、数字、中划线、下划线和点。
  data.[N].namespace
    string    **参数解释**：镜像所属组织，可以在SWR控制台“组织管理”创建和查看。
    **取值范围**：不涉及。
  data.[N].origin
    string    **参数解释**：指定镜像来源。
    **取值范围**：枚举类型，取值如下：
    - CUSTOMIZE: 用户自定义构建镜像。
    - IMAGE_SAVE：Notebook实例保存镜像。
  data.[N].resource_categories.[N]
    array<string>    **参数解释**：镜像支持的规格。元素为枚举类型，取值如下：
    - CPU
    - GPU
    - [ASCEND](tag:hc,hk,fcs_super)
  data.[N].service_type
    string    **参数解释**：镜像支持服务类型。
    **取值范围**：枚举类型，取值如下：
    - COMMON：通用镜像。
    - INFERENCE: 建议仅在推理部署场景使用。
    - TRAIN: 建议仅在训练任务场景使用。
    - DEV: 建议仅在开发调测场景使用。
    - UNKNOWN: 未明确设置的镜像支持的服务类型。
  data.[N].size
    integer    **参数解释**：镜像大小（单位KB）。
    **取值范围**：不涉及。
  data.[N].status
    string    **参数解释**：镜像状态。
    **取值范围**：枚举类型，取值如下：
    - INIT：初始化。
    - CREATING：镜像保存中，此时Notebook不可用。
    - CREATE_FAILED：镜像保存失败。
    - ERROR：错误。
    - DELETED：已删除。
    - ACTIVE：镜像保存成功，保存的镜像可以在SWR控制台查看，同时可以基于保存的镜像创建Notebook实例。
  data.[N].status_message
    string    **参数解释**：镜像保存操作过程中，构建信息展示。
    **取值范围**：不涉及。
  data.[N].swr_path
    string    **参数解释**：SWR镜像地址。
    **取值范围**：不涉及。
  data.[N].tag
    string    **参数解释**：镜像Tag。
    **取值范围**：不涉及。
  data.[N].type
    string    **参数解释**：镜像类型。
    **取值范围**：枚举类型，取值如下：
    - BUILD_IN：系统内置镜像。
    - DEDICATED：用户保存的镜像。
  data.[N].update_at
    integer    **参数解释**：镜像最后更新的时间，UTC毫秒。
    **取值范围**：不涉及。
  data.[N].visibility
    string    **参数解释**：镜像可见度。
    **取值范围**：枚举类型，取值如下：
    - PRIVATE：私有镜像。
    - PUBLIC: 所有用户可以根据image_id来进行只读使用。
  data.[N].workspace_id
    string    **参数解释**：工作空间ID。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围**：不涉及。
  data.[N].flavor_type
    string    **参数解释**：镜像的资源类型。
    **取值范围**：枚举类型，取值如下：
    -ASCEND_SNT9：昇腾910芯片。
    -ASCEND_SNT9B：昇腾910B芯片。
    -ASCEND_SNT3：昇腾310芯片。
  data.[N].swr_instance_id
    string    **参数解释**：SWR企业仓库ID。未使用SWR企业仓时该字段为null。
    **约束限制**：不涉及。
    **取值范围**：128位UUID。
    **默认取值**：null。
  data.[N].show_name
    string    **参数解释**：镜像展示名称，仅预置镜像具备该字段。
  data.[N].show_tag
    string    **参数解释**：镜像展示版本号，仅预置镜像具备该字段。
  data.[N].tags.[N].key
    string    **参数解释**：TMS标签的key。
    **取值范围**：不涉及。
  data.[N].tags.[N].value
    string    **参数解释**：TMS标签的value。
    **取值范围**：不涉及。
  pages
    integer    **参数解释**：总的页数。
    **取值范围**：正整数。
  size
    integer    **参数解释**：每一页的数量。
    **取值范围**：正整数。
  total
    integer    **参数解释**：总的记录数量。
    **取值范围**：非负整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 4,
  "data": [
    {
      "arch": "x86_64",
      "create_at": 1638841805439,
      "description": "AI inference application development, preconfigured ModelBox and AI engine LibTorch, only SSH connection supported.",
      "dev_services": [
        "AI_FLOW",
        "SSH"
      ],
      "id": "e1a07296-22a8-4f05-8bc8-e936c8e54103",
      "name": "modelbox1.3.0-libtorch1.9.1-cuda10.2-cudnn8-euler2.9.6",
      "resource_categories": [
        "GPU"
      ],
      "service_type": "TRAIN",
      "status": "ACTIVE",
      "swr_path": "swr.xxx.com/atelier/modelarts-modelbox-libtorch-gpu-x86:1.3.0-20221027202714-160a680",
      "tag": "1.3.0-20221027202714-160a680",
      "type": "BUILD_IN",
      "update_at": 1638234504492,
      "workspace_id": "0"
    },
    {
      "arch": "x86_64",
      "create_at": 1638841805439,
      "description": "CPU and GPU general algorithm development and training, preconfigured with AI engine PyTorch1.8",
      "dev_services": [
        "NOTEBOOK",
        "SSH"
      ],
      "id": "278e88d1-5b71-4766-8502-b3ba72e824d9",
      "name": "pytorch1.8-cuda10.2-cudnn7-ubuntu18.04",
      "resource_categories": [
        "GPU",
        "CPU"
      ],
      "service_type": "COMMON",
      "status": "ACTIVE",
      "swr_path": "swr.xxx.com/atelier/pytorch_1_8:pytorch_1.8.0-cuda_10.2-py_3.7-ubuntu_18.04-x86_64-20220926104358-041ba2e",
      "tag": "pytorch_1.8.0-cuda_10.2-py_3.7-ubuntu_18.04-x86_64-20220926104358-041ba2e",
      "type": "BUILD_IN",
      "update_at": 1638234504492,
      "workspace_id": "0"
    }
  ],
  "pages": 54,
  "size": 2,
  "total": 107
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
