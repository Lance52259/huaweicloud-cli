# RegisterImage

注册自定义镜像接口用于将用户自定义的镜像注册到ModelArts镜像管理。该接口适用于以下场景：当用户需要将自己的自定义镜像（如特定算法环境、工具链或配置）集成到ModelArts平台时，可通过此接口将镜像注册到镜像管理中以便后续使用。使用该接口的前提条件是用户具备ModelArts镜像管理权限，并且需要提供有效的镜像地址和符合要求的镜像格式。注册操作完成后，自定义镜像将被成功添加到ModelArts镜像列表中，用户可以在后续任务中选择使用该镜像。若镜像地址无效、镜像格式不符合要求或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --swr_path
    required    string    body    **参数解释**：SWR镜像地址。
    **约束限制**：不涉及。
    **取值范围**：长度最长为2048个字符，最短为16个字符，地址格式为：[仓库地址[:端口]]/[命名空间]/[镜像名称]:[标签]。
    **默认取值**：不涉及。
  --arch
    optional    string    body    **参数解释**：该镜像所支持处理器架构类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - X86_64：x86处理器架构。
    - AARCH64：ARM体系架构。
    
    **默认取值**：X86_64。
  --description
    optional    string    body    **参数解释**：该镜像所对应的描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度限制512个字符。
    **默认取值**：不涉及。
  --flavor_type
    optional    string    body    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    -ASCEND_SNT9：昇腾910芯片。
    -ASCEND_SNT9B：昇腾910B芯片。
    -ASCEND_SNT3：昇腾310芯片。
    
    **默认取值**：不涉及。
  --origin
    optional    string    body    **参数解释**：指定镜像来源，可选项。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - CUSTOMIZE: 用户自定义构建镜像。
    - IMAGE_SAVE：Notebook实例保存镜像。
    
    **默认取值**：CUSTOMIZE。
  --read_me
    optional    string    body    **参数解释**：镜像指导。
    **参数约束**：不涉及。
    **取值范围**：字符串长度限制为3000个字符。
    **默认取值**：不涉及。
  --resource_category.[N]
    optional    array<string>    body    **参数解释**：镜像支持的规格，默认值CPU、GPU。 枚举值如下：
    - CPU
    - GPU
    - [ASCEND](tag:hc,hk,fcs_super)。
    
    **约束限制**：不涉及。
  --service_type
    optional    string    body    **参数解释**：镜像支持服务类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - COMMON：通用镜像。
    - INFERENCE: 建议仅在推理部署场景使用。
    - TRAIN: 建议仅在训练任务场景使用。
    - DEV: 建议仅在开发调测场景使用。
    - UNKNOWN: 未明确设置的镜像支持的服务类型。
    
    **默认取值**：UNKNOWN。
  --services.[N]
    optional    array<string>    body    **参数解释**：镜像支持的服务，默认值NOTEBOOK、SSH。枚举值如下:
    - NOTEBOOK：镜像支持通过https协议访问Notebook。
    - SSH：镜像支持本地IDE通过SSH协议远程连接Notebook。
    
    **约束限制**：不涉及。
  --swr_instance_id
    optional    string    body    **参数解释**：企业版SWR仓库ID。
    **参数约束**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tags.[N]
    optional    array<string>    body    **参数解释**：该镜像所属镜像组对应的标签。
    **约束限制**：最大支持20个标签。
    **取值范围**：key值最大支持长度128，value值最大支持255。
    **默认取值**：不涉及。
  --visibility
    optional    string    body    **参数解释**：镜像可见度。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - PRIVATE：私有镜像。
    - PUBLIC: 所有用户可以根据image_id来进行只读使用。
    
    **默认取值**：PRIVATE。
  --workspace_id
    optional    string    body    **参数解释**：工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **约束限制**：不涉及。
    **取值范围**：0或32位仅包含字符0-9或小写字母a-z的字符串。
    **默认取值**：0。
```

## 请求示例

1. 执行 `hcloud ModelArts RegisterImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts RegisterImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "arch": "value",
    "description": "value",
    "flavor_type": "value",
    "origin": "value",
    "read_me": "value",
    "resource_category": [
      {}
    ],
    "service_type": "value",
    "services": [
      {}
    ],
    "swr_instance_id": "value",
    "swr_path": "value",
    "tags": [
      {}
    ],
    "visibility": "value",
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts RegisterImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  arch
    string    **参数解释**：该镜像所支持处理器架构类型。
    **取值范围**：枚举类型，取值如下：
    - X86_64：x86处理器架构。
    - AARCH64：ARM体系架构。
  create_at
    integer    **参数解释**：镜像创建的时间，UTC毫秒。
    **取值范围**：不涉及。
  description
    string    **参数解释**：该镜像所对应的描述信息。
    **取值范围**：长度限制512个字符。
  dev_services.[N]
    array<string>    **参数解释**：镜像支持的服务。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：镜像支持通过https协议访问Notebook。
    - SSH：镜像支持本地IDE通过SSH协议远程连接Notebook。
  id
    string    **参数解释**：待创建Notebook实例的镜像，需要指定镜像ID，ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID）。预置镜像的ID参考[查询支持的镜像列表](ListImage.xml)获取。
    **取值范围**：不涉及。
  name
    string    **参数解释**：镜像名称。
    **取值范围**：长度限制512个字符，支持小写字母、数字、中划线、下划线和点。
  namespace
    string    **参数解释**：镜像所属组织，可以在SWR控制台“组织管理”创建和查看。
    **取值范围**：不涉及。
  origin
    string    **参数解释**：指定镜像来源。
    **取值范围**：枚举类型，取值如下：
    - CUSTOMIZE：用户自定义构建镜像。
    - IMAGE_SAVE：Notebook实例保存镜像。
  resource_categories.[N]
    array<string>    **参数解释**：镜像支持的规格。枚举类型，取值如下：
    - CPU
    - GPU
    - [ASCEND](tag:hc,hk,fcs_super)
  service_type
    string    **参数解释**：镜像支持服务类型。
    **取值范围**：枚举类型，取值如下：
    - COMMON：通用镜像。
    - INFERENCE：建议仅在推理部署场景使用。
    - TRAIN：建议仅在训练任务场景使用。
    - DEV：建议仅在开发调测场景使用。
    - UNKNOWN：未明确设置的镜像支持的服务类型。
  size
    integer    **参数解释**：镜像大小（单位KB）。
    **取值范围**：不涉及。
  status
    string    **参数解释**：镜像状态。
    **取值范围**：枚举类型，取值如下：
    - INIT：初始化。
    - CREATING：镜像保存中，此时Notebook不可用。
    - CREATE_FAILED：镜像保存失败。
    - ERROR：错误。
    - DELETED：已删除。
    - ACTIVE：镜像保存成功，保存的镜像可以在SWR控制台查看，同时可以基于保存的镜像创建Notebook实例。
  status_message
    string    **参数解释**：镜像保存操作过程中，构建信息展示。
    **取值范围**：不涉及。
  support_res_categories.[N]
    array<string>    **参数解释**：镜像支持的规格。 枚举类型，取值如下：
    - CPU
    - GPU
    - [ASCEND](tag:hc,hk,fcs_super)
  swr_path
    string    **参数解释**：SWR镜像地址。
    **取值范围**：不涉及。
  tag
    string    **参数解释**：镜像Tag。
    **取值范围**：不涉及。
  type
    string    **参数解释**：镜像类型。
    **取值范围**：枚举类型，取值如下：
    - BUILD_IN：系统内置镜像。
    - DEDICATED：用户保存的镜像。
  update_at
    integer    **参数解释**：镜像最后更新的时间，UTC毫秒。
    **取值范围**：不涉及。
  visibility
    string    **参数解释**：镜像可见度。
    **取值范围**：枚举类型，取值如下：
    - PRIVATE：私有镜像。
    - PUBLIC：所有用户可以根据image_id来进行只读使用。
  workspace_id
    string    **参数解释**：工作空间ID。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围**：不涉及。
  flavor_type
    string    **参数解释**：镜像的资源类型。
    **取值范围**：枚举类型，取值如下：
    - ASCEND_SNT9：昇腾910芯片。
    - ASCEND_SNT9B：昇腾910B芯片。
    - ASCEND_SNT3：昇腾310芯片。
  swr_instance_id
    string    参数解释：SWR企业仓库ID。未使用SWR企业仓时该字段为null。
    约束限制：不涉及。
    取值范围：128位UUID。
    默认取值：null。
  show_name
    string    **参数解释**：镜像展示名称，仅预置镜像具备该字段。
  show_tag
    string    **参数解释**：镜像展示版本号，仅预置镜像具备该字段。
  tags.[N].key
    string    **参数解释**：TMS标签的key。
    **取值范围**：不涉及。
  tags.[N].value
    string    **参数解释**：TMS标签的value。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "arch": "x86_64",
  "create_at": 1671708630448,
  "description": "",
  "dev_services": [
    "NOTEBOOK",
    "SSH"
  ],
  "id": "708ca95d-c601-4dc7-86b9-670adfd5e818",
  "name": "pytorch_1_8",
  "namespace": "op_svc_modelarts_container2",
  "origin": "CUSTOMIZE",
  "resource_categories": [
    "CPU"
  ],
  "service_type": "UNKNOWN",
  "size": 3376133259,
  "status": "ACTIVE",
  "swr_path": "swr.xxx.com/op_svc_modelarts_container2/pytorch_1_8:train-pytorch_1.8.0-cuda_10.2-py_3.7",
  "tag": "train-pytorch_1.8.0-cuda_10.2-py_3.7",
  "type": "DEDICATED",
  "update_at": 1671708630448,
  "visibility": "PRIVATE",
  "workspace_id": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
