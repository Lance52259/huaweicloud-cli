# CreateImage

通过运行的实例保存成容器镜像接口用于将正在运行的实例保存为容器镜像。该接口适用于以下场景：用户需要保存当前运行环境以便后续使用或开发时，可通过此接口将实例保存为镜像。使用该接口的前提条件是用户已登录系统并具有访问目标实例的权限，同时实例必须处于运行状态。调用该接口后，系统将保存实例的当前状态为容器镜像，包括安装的依赖包和插件。若用户无权限访问指定实例或实例未运行，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/notebooks/{{id}}/create-image`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Notebook实例ID。ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID），可通过调用[[查询Notebook实例列表接口](https://support.huaweicloud.com/api-modelarts/ListNotebooks.html#section0)](tag:hc)[[查询Notebook实例列表接口](https://support.huaweicloud.com/intl/zh-cn/api-modelarts/ListNotebooks.html#section0)](tag:hk)获取。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：镜像名称。
    **约束限制**：不涉及。
    **取值范围**：长度限制为128个字符，支持小写字母、数字、中划线、下划线和点，字符串必须以小写字母或数字开头和结尾。
    **默认取值**：不涉及。
  --namespace
    required    string    body    **参数解释**：镜像所属组织，可以在SWR控制台“组织管理”创建和查看。
    **约束限制**：不涉及。
    **取值范围**：长度限制为64个字符，支持大小写字母、数字、中划线、下划线和点号，且必须是小写字母开头。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：该镜像所对应的描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度限制512个字符。
    **默认取值**：不涉及。
  --swr_instance_domain
    optional    string    body    **参数解释**：企业版SWR仓库域名。
    **参数约束**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --swr_instance_id
    optional    string    body    **参数解释**：企业版SWR仓库ID。
    **参数约束**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tag
    optional    string    body    **参数解释**：镜像tag。
    **约束限制**：不涉及。
    **取值范围**：长度限制64个字符，支持大小写字母、数字、中划线、下划线和点号。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    body    **参数解释**：工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：0。
```

## 请求示例

1. 执行 `hcloud ModelArts CreateImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "namespace": "value",
    "swr_instance_domain": "value",
    "swr_instance_id": "value",
    "tag": "value",
    "workspace_id": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts CreateImage --cli-profile=profileName --cli-jsonInput=request.json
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
  "create_at": 1671786468811,
  "description": "notebook2.0 20200816",
  "dev_services": [
    "SSH",
    "NOTEBOOK"
  ],
  "id": "4e0d1854-63e5-4517-b683-a0ee97a692a1",
  "name": "pytorch1_4",
  "namespace": "atelier-auto",
  "origin": "IMAGE_SAVE",
  "resource_categories": [
    "CPU",
    "GPU"
  ],
  "service_type": "TRAIN",
  "status": "INIT",
  "swr_path": "swr.xxxxx.com/atelier-auto/pytorch1_4:20221223",
  "tag": "20221223",
  "type": "DEDICATED",
  "update_at": 1671786468811,
  "visibility": "PRIVATE",
  "workspace_id": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
