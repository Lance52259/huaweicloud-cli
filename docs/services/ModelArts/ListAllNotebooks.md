# ListAllNotebooks

查询所有Notebook实例列表接口用于获取所有已创建的Notebook实例信息。该接口适用于以下场景：用户需要全面了解当前系统中所有Notebook实例的状态、资源使用情况或管理多个Notebook实例时，可通过此接口获取相关信息。使用该接口的前提条件是用户已创建Notebook实例，并且具有相应的查询权限。调用成功后，系统将返回所有Notebook实例的列表，包含实例ID、状态、创建时间等详细信息。若用户无权限访问，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/notebooks/all`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --billing
    optional    string    query    **参数解释**：实例计费类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - COMPUTE：计算资源计费
    - STORAGE：存储资源计费
    - ALL：所有计费类型
    
    **默认取值**：不涉及。
  --description
    optional    string    query    **参数解释**：实例描述信息，支持模糊匹配查询。
    **约束限制**：不涉及。
    **取值范围**：长度限制为512字符，不可包含特殊字符<>。
    **默认取值**：不涉及。
  --feature
    optional    string    query    **参数解释**：实例类别。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - DEFAULT：CodeLab免费规格实例，每个用户最多只能创建一个。
    - NOTEBOOK：计费规格实例。
    
    **默认取值**：NOTEBOOK。
  --flavor
    optional    string    query    **参数解释**：实例的机器规格编码，支持模糊匹配查询。如下规格仅供参考，实际支持的规格以具体区域为准。
    modelarts.vm.cpu.2u：Intel CPU通用规格，用于快速数据探索和实验。
    modelarts.vm.cpu.8u：Intel CPU算力增强型，适用于密集计算场景下运算。
    **约束限制**：不支持专属资源池的自定义规格查询。
    **取值范围**：长度限制1-256字符，支持数字、大小写字母、小数点、下划线或中划线。
    **默认取值**：不涉及。
  --id
    optional    string    query    **参数解释**：Notebook实例ID。ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID），可通过调用[[查询Notebook实例列表接口](https://support.huaweicloud.com/api-modelarts/ListNotebooks.html#section0)](tag:hc)[[查询Notebook实例列表接口](https://support.huaweicloud.com/intl/zh-cn/api-modelarts/ListNotebooks.html#section0)](tag:hk)获取。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --image_id
    optional    string    query    **参数解释**：待创建Notebook实例的镜像，需要指定镜像ID。ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID）。镜像的ID可通过调用[[查询支持的镜像列表](https://support.huaweicloud.com/api-modelarts/ListImage.html)](tag:hc)[[查询支持的镜像列表](https://support.huaweicloud.com/intl/zh-cn/api-modelarts/ListImage.html)](tag:hk)接口获取。
    **约束限制**：不涉及。
    **取值范围**：调用[[查询支持的镜像列表](https://support.huaweicloud.com/api-modelarts/ListImage.html)](tag:hc)[[查询支持的镜像列表](https://support.huaweicloud.com/intl/zh-cn/api-modelarts/ListImage.html)](tag:hk)接口获取的合法镜像ID列表。
    **默认取值**：不涉及。
  --ip
    optional    string    query    **参数解释**：节点IP。
    **约束限制**：不涉及。
    **取值范围**：正确的IPv4地址，暂不支持IPv6地址。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：每一页显示实例的数量。
    **约束限制**：不涉及。
    **取值范围**：[10,20,50]。
    **默认取值**：10。
  --name
    optional    string    query    **参数解释**：实例名称，支持模糊匹配查询。
    **约束限制**：不涉及。
    **取值范围**：长度限制128个字符，支持大小写字母、数字、中划线和下划线。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：分页记录的起始位置偏移量。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：0。
  --owner
    optional    string    query    **参数解释**：实例归属的用户ID，在大账号/有admin权限场景下生效，值通常为当前登录用户ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32位小写字母、数字。
    **默认取值**：不涉及。
  --pool_id
    optional    string    query    **参数解释**：专属资源池ID，获取方法请参见[查询资源池列表](ListPools.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度最长为64个字符，最短为4个字符，支持小写字母、数字、中划线，且必须是小写字母开头，小写字母或数字结尾。
    **默认取值**：不涉及。
  --pool_name
    optional    string    query    **参数解释**：专属资源池名称，支持模糊匹配查询。
    **约束限制**：不涉及。
    **取值范围**：长度限制1-64字符，支持数字、大小写字母和中划线。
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
  --status
    optional    string    query    **参数解释**：实例状态。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - INIT：初始化
    - CREATING：创建中
    - STARTING：启动中
    - STOPPING：停止中
    - DELETING：删除中
    - RUNNING：运行中
    - STOPPED：已停止
    - SNAPSHOTTING：快照中(保存镜像时的状态)
    - CREATE_FAILED：创建失败
    - START_FAILED：启动失败
    - DELETE_FAILED：删除失败
    - ERROR：错误
    - DELETED：已删除
    - FROZEN：冻结
    
    **默认取值**：不涉及。
  --swr_path
    optional    string    query    **参数解释**：SWR镜像路径，该参数是针对返回参数NotebookResp中Image的swr_path属性进行模糊匹配查询。
    **约束限制**：不涉及。
    **取值范围**：长度限制2048个字符，支持数字、大小写字母、下划线、中划线、点号、冒号和斜杠，0-2048个字符。
    **默认取值**：不涉及。
  --tags
    optional    string    query    **参数解释**：实例标签信息。
    **约束限制**：不涉及。
    **取值范围**：不以逗号，竖划线开头，不以逗号结尾，不出现连续的竖划线和逗号，允许中文、西文、葡文等语言以及空格_.:/=+-@特殊字符，且字符间以逗号或者竖划线分割。例：tag_key1|tag_value1,tag_key2|tag_value2。
    **默认取值**：不涉及。
  --username
    optional    string    query    **参数解释**：实例创建用户名称，支持模糊匹配查询。
    **约束限制**：不涉及。
    **取值范围**：长度限制1-256字符，支持数字、大小写字母、小数点、下划线或中划线。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    **参数解释**：工作空间ID。获取方法请参见[[查询工作空间列表](ListWorkspace.xml)](tag:hc,hk)。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ListAllNotebooks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListAllNotebooks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "billing": "value",
    "description": "value",
    "feature": "value",
    "flavor": "value",
    "id": "value",
    "image_id": "value",
    "ip": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "owner": "value",
    "pool_id": "value",
    "pool_name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "swr_path": "value",
    "tags": "value",
    "username": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ListAllNotebooks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：正整数。
  data.[N].action_progress.[N].status
    string    **参数解释**：任务某个步骤的状态。
    **取值范围**：枚举类型，取值如下：
    - WAITING：等待中
    - PROCESSING：处理中
    - FAILED：任务失败
    - COMPLETED：任务完成
  data.[N].action_progress.[N].step
    integer    **参数解释**：任务的步骤。
    **取值范围**：枚举类型，取值如下：
    - 1：准备存储
    - 2：准备计算资源
    - 3：配置网络
    - 4：初始化实例
  data.[N].action_progress.[N].description
    string    **参数解释**：任务某个步骤的描述。
    **取值范围**：不涉及。
  data.[N].description
    string    **参数解释**：实例描述。
    **取值范围**：不涉及。
  data.[N].endpoints.[N].dev_service
    string    **参数解释**：访问Notebook的途径。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：可以通过https协议访问Notebook。
    - SSH：可以通过SSH协议远程连接Notebook。
  data.[N].endpoints.[N].service
    string    **参数解释**：访问Notebook的途径。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：可以通过https协议访问Notebook。
    - SSH：可以通过SSH协议远程连接Notebook。
  data.[N].endpoints.[N].uri
    string    **参数解释**：实例私有IP地址。
    **取值范围**：不涉及。
  data.[N].endpoints.[N].key_pair_names.[N]
    array<string>    **参数解释**：SSH密钥对名称列表，允许设置多个密钥对实现同时对SSH实例的访问。
    **取值范围**：不涉及。
  data.[N].endpoints.[N].extensions.{*}
    string    **参数解释**：通过应用专属URL直接打开应用进入远程开发模式。包含应用的各种扩展配置。key表示扩展配置名称，value表示扩展配置值。
  data.[N].fail_reason
    string    **参数解释**：实例失败原因。
    **取值范围**：不涉及。
  data.[N].flavor
    string    **参数解释**：实例规格，
    1.当用户选择系统规格时，返回值为系统规格码；
    2.当用户创建实例时选择了自定义规格，则此字段会固定返回"custom.flavor.spec.code"。
    **取值范围**：不涉及。
  data.[N].custom_spec.gpu
    number    **参数描述**：实例申请的GPU卡数。
    **取值范围**：不涉及。
  data.[N].custom_spec.gpu_type
    string    **参数描述**：实例申请的GPU加速卡类型。
    **取值范围**：不涉及。
  data.[N].custom_spec.cpu
    number    **参数描述**：实例申请的CPU核数大小。
    **取值范围**：整数部分最多10位，小数部分最多2位，且数值不得小于0.4。
  data.[N].custom_spec.memory
    number    **参数描述**：实例申请的内存大小。
    **取值范围**：必须是整数，整数部分最多10位，且数值不得小于513。
  data.[N].custom_spec.arch
    string    **参数描述**：实例申请的CPU架构。
    **取值范围**：枚举类型，取值如下：
    
    - X86_64：x86架构
    - AARCH64：ARM架构
  data.[N].custom_spec.category
    string    **参数描述**：实例申请的规格类型。
    **取值范围**：枚举类型，取值如下：
    
    - CPU：CPU规格。
    - GPU：GPU规格。
  data.[N].custom_spec.resource_flavor
    string    **参数解释**：实例选择的目标资源池节点实例规格。
    **取值范围**：不涉及。
  data.[N].id
    string    **参数解释**：实例ID。
    **取值范围**：不涉及。
  data.[N].image.arch
    string    **参数解释**：该镜像所支持处理器架构类型。
    **取值范围**：枚举类型，取值如下：
    - X86_64：x86处理器架构。
    - AARCH64：ARM体系架构。
  data.[N].image.create_at
    integer    **参数解释**：镜像创建的时间，UTC毫秒。
    **取值范围**：不涉及。
  data.[N].image.description
    string    **参数解释**：该镜像所对应的描述信息。
    **取值范围**：长度限制512个字符。
  data.[N].image.dev_services.[N]
    array<string>    **参数解释**：镜像支持的服务。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：镜像支持通过https协议访问Notebook。
    - SSH：镜像支持本地IDE通过SSH协议远程连接Notebook。
  data.[N].image.id
    string    **参数解释**：待创建Notebook实例的镜像，需要指定镜像ID，ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID）。预置镜像的ID参考[查询支持的镜像列表](ListImage.xml)获取。
    **取值范围**：不涉及。
  data.[N].image.name
    string    **参数解释**：镜像名称。
    **取值范围**：长度限制512个字符，支持小写字母、数字、中划线、下划线和点。
  data.[N].image.namespace
    string    **参数解释**：镜像所属组织，可以在SWR控制台“组织管理”创建和查看。
    **取值范围**：不涉及。
  data.[N].image.origin
    string    **参数解释**：指定镜像来源。
    **取值范围**：枚举类型，取值如下：
    - CUSTOMIZE：用户自定义构建镜像。
    - IMAGE_SAVE：Notebook实例保存镜像。
  data.[N].image.resource_categories.[N]
    array<string>    **参数解释**：镜像支持的规格。枚举类型，取值如下：
    - CPU
    - GPU
    - [ASCEND](tag:hc,hk,fcs_super)
  data.[N].image.service_type
    string    **参数解释**：镜像支持服务类型。
    **取值范围**：枚举类型，取值如下：
    - COMMON：通用镜像。
    - INFERENCE：建议仅在推理部署场景使用。
    - TRAIN：建议仅在训练任务场景使用。
    - DEV：建议仅在开发调测场景使用。
    - UNKNOWN：未明确设置的镜像支持的服务类型。
  data.[N].image.size
    integer    **参数解释**：镜像大小（单位KB）。
    **取值范围**：不涉及。
  data.[N].image.status
    string    **参数解释**：镜像状态。
    **取值范围**：枚举类型，取值如下：
    - INIT：初始化。
    - CREATING：镜像保存中，此时Notebook不可用。
    - CREATE_FAILED：镜像保存失败。
    - ERROR：错误。
    - DELETED：已删除。
    - ACTIVE：镜像保存成功，保存的镜像可以在SWR控制台查看，同时可以基于保存的镜像创建Notebook实例。
  data.[N].image.status_message
    string    **参数解释**：镜像保存操作过程中，构建信息展示。
    **取值范围**：不涉及。
  data.[N].image.support_res_categories.[N]
    array<string>    **参数解释**：镜像支持的规格。 枚举类型，取值如下：
    - CPU
    - GPU
    - [ASCEND](tag:hc,hk,fcs_super)
  data.[N].image.swr_path
    string    **参数解释**：SWR镜像地址。
    **取值范围**：不涉及。
  data.[N].image.tag
    string    **参数解释**：镜像Tag。
    **取值范围**：不涉及。
  data.[N].image.type
    string    **参数解释**：镜像类型。
    **取值范围**：枚举类型，取值如下：
    - BUILD_IN：系统内置镜像。
    - DEDICATED：用户保存的镜像。
  data.[N].image.update_at
    integer    **参数解释**：镜像最后更新的时间，UTC毫秒。
    **取值范围**：不涉及。
  data.[N].image.visibility
    string    **参数解释**：镜像可见度。
    **取值范围**：枚举类型，取值如下：
    - PRIVATE：私有镜像。
    - PUBLIC：所有用户可以根据image_id来进行只读使用。
  data.[N].image.workspace_id
    string    **参数解释**：工作空间ID。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围**：不涉及。
  data.[N].image.flavor_type
    string    **参数解释**：镜像的资源类型。
    **取值范围**：枚举类型，取值如下：
    - ASCEND_SNT9：昇腾910芯片。
    - ASCEND_SNT9B：昇腾910B芯片。
    - ASCEND_SNT3：昇腾310芯片。
  data.[N].image.swr_instance_id
    string    参数解释：SWR企业仓库ID。未使用SWR企业仓时该字段为null。
    约束限制：不涉及。
    取值范围：128位UUID。
    默认取值：null。
  data.[N].image.show_name
    string    **参数解释**：镜像展示名称，仅预置镜像具备该字段。
  data.[N].image.show_tag
    string    **参数解释**：镜像展示版本号，仅预置镜像具备该字段。
  data.[N].image.tags.[N].key
    string    **参数解释**：TMS标签的key。
    **取值范围**：不涉及。
  data.[N].image.tags.[N].value
    string    **参数解释**：TMS标签的value。
    **取值范围**：不涉及。
  data.[N].lease.create_at
    integer    **参数解释**：实例创建的时间，UTC毫秒。
    **取值范围**：不涉及。
  data.[N].lease.duration
    integer    **参数解释**：实例运行时长，以创建时间为起点计算，即“创建时间+duration > 当前时刻”时，系统会自动停止实例。
    **取值范围**：不涉及。
  data.[N].lease.enable
    boolean    **参数解释**：是否启用自动停止功能。
    **取值范围**：布尔类型：
    - true：启动自动停止功能。
    - false：关闭自动停止功能。
  data.[N].lease.type
    string    **参数解释**：自动停止类别。
    **取值范围**：枚举类型，取值如下：
    - TIMING：自动停止。
    - IDLE：空闲停止。
  data.[N].lease.update_at
    integer    **参数解释**：实例最后更新（不包括探活心跳）的时间，UTC毫秒。
    **取值范围**：不涉及。
  data.[N].name
    string    **参数解释**：实例名称。
    **取值范围**：不涉及。
  data.[N].pool.id
    string    **参数解释**：专属资源池ID。
    **取值范围**：不涉及。
  data.[N].pool.name
    string    **参数解释**：专属资源池名称。
    **取值范围**：不涉及。
  data.[N].status
    string    **参数解释**：实例状态。
    **取值范围**：枚举类型，取值如下：
    - INIT：初始化
    - CREATING：创建中
    - STARTING：启动中
    - STOPPING：停止中
    - DELETING：删除中
    - RUNNING：运行中
    - STOPPED：已停止
    - SNAPSHOTTING：快照中(保存镜像时的状态)
    - CREATE_FAILED：创建失败
    - START_FAILED：启动失败
    - DELETE_FAILED：删除失败
    - ERROR：错误
    - DELETED：已删除
    - FROZEN：冻结
  data.[N].token
    string    **参数解释**：Notebook鉴权使用的token信息。
    **取值范围**：不涉及。
  data.[N].url
    string    **参数解释**：实例访问的URL。
    **取值范围**：不涉及。
  data.[N].volume.capacity
    integer    **参数解释**：存储容量。
    **取值范围**：EVS默认5G，EFS默认50G，最大限制4096G。
  data.[N].volume.category
    string    **参数解释**：支持的存储类型。不同存储类型的差异，详见[[开发环境中如何选择存储](https://support.huaweicloud.com/usermanual-standard-modelarts/devtool-modelarts_0004.html#section6)](tag:hc)[[开发环境中如何选择存储](https://support.huaweicloud.com/intl/zh-cn/usermanual-standard-modelarts/devtool-modelarts_0004.html#section5)](tag:hk)[《用户指南》的“开发环境中如何选择存储”章节](tag:fcs,fcs-super)。
    **取值范围**：枚举类型，取值如下：
    - SFS：弹性文件服务
    - EVS：云硬盘
    - OBS：对象存储服务
    - OBSFS：并行文件系统
    - EFS：弹性文件服务（SFS Turbo）
  data.[N].volume.mount_path
    string    **参数解释**：存储挂载至Notebook实例的目录，当前固定在/home/ma-user/work/下。
    **取值范围**：不涉及。
  data.[N].volume.ownership
    string    **参数解释**：资源所属。
    **取值范围**：枚举类型，取值如下：
    - MANAGED：托管，即资源在服务上。
    - DEDICATED：非托管，即资源在用户账号上，只有在category为EFS时支持。
  data.[N].volume.status
    string    **参数解释**：EVS扩容状态，扩容时的状态为RESIZING，此时实例可以正常使用。
    **取值范围**：不涉及。
  data.[N].volume.id
    string    **参数解释**：EFS专属存储盘ID或OBS存储ID，只有作为扩展存储时返回。
    **取值范围**：不涉及。
  data.[N].volume.read_only
    boolean    **参数解释**：扩展存储挂载目录是否只读。
    **取值范围**：不涉及。
  data.[N].volume.dew_secret_name
    string    **参数解释**：DEW存储的用户AKSK凭据名称。
    **取值范围**：不涉及。
  data.[N].volume.evs_sku_code
    string    **参数解释**：规格包含的evs时，evs存储的sku编码。
    **取值范围**：不涉及。
  data.[N].volume.uri
    string    **参数解释**：只有当category为EFS或OBS或OBSFS时，挂载存储源路径。
    **取值范围**：不涉及。
  data.[N].volume.mount_type
    string    **参数解释**：存储挂载类型。
    **取值范围**：枚举类型，取值如下：
    
    - STATIC:不支持在实例运行期间挂载以及卸载的存储
    - DYNAMIC:支持在实例运行期间挂载以及卸载的存储
  data.[N].workspace_id
    string    **参数解释**：工作空间ID。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围**：不涉及。
  data.[N].feature
    string    **参数解释**：实例类别。
    **取值范围**：枚举类型，取值如下：
    - DEFAULT：CodeLab免费规格实例，每个用户最多只能创建一个。
    - NOTEBOOK：计费规格实例。
  data.[N].billing_items.[N]
    array<string>    **参数解释**：计费资源类型。枚举类型，取值如下：
    - STORAGE：存储资源计费。
    - COMPUTE：计算资源计费。
    - ALL：所有计费类型。
  data.[N].user.id
    string    **参数解释**：用户ID。
    **取值范围**：不涉及。
  data.[N].user.name
    string    **参数解释**：用户名。
    **取值范围**：不涉及。
  data.[N].user.domain.id
    string    **参数解释**：账号ID。
    **取值范围**：不涉及。
  data.[N].user.domain.name
    string    **参数解释**：账号名。
    **取值范围**：不涉及。
  data.[N].affinity.required_during_scheduling_ignored_during_execution.[N].key
    string    **参数解释**：亲和度描述具体信息。 该标签可以使用系统默认的标签，也可以使用自定义标签。系统默认的节点标签详情请参见[[管理节点标签](https://support.huaweicloud.com/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hc)[[管理节点标签](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hk)。
    **约束限制**：标签是键值对。有效的标签键有两个段：可选的前缀和名称，用斜杠（/）分隔。
    **取值范围**：名称段是必需的，必须小于等于 63 个字符，以字母数字字符（[a-z0-9A-Z]）开头和结尾， 带有破折号（-），下划线（_），点（ .）和之间的字母数字;前缀是可选的。如果指定，前缀必须是 DNS 子域：由点（.）分隔的一系列 DNS 标签，总共不超过 253 个字符， 后跟斜杠（/）.请参见[标签和选择算符](https://kubernetes.io/zh-cn/docs/concepts/overview/working-with-objects/labels/)
    **默认取值**：不涉及。
  data.[N].affinity.required_during_scheduling_ignored_during_execution.[N].operator
    string    **参数解释**：操作符
    **约束限制**：不涉及
    **取值范围**：可以设置六种匹配关系（In、NotIn、Exists、DoesNotExist、Gt、Lt）。
    
    In：亲和/反亲和对象的标签在标签值列表（values字段）中。
    NotIn：亲和/反亲和对象的标签不在标签值列表（values字段）中。
    Exists：亲和/反亲和对象存在指定标签名。
    DoesNotExist：亲和/反亲和对象不存在指定标签名。
    Gt：调度节点的标签值大于列表值 （字符串比较）。
    Lt：调度节点的标签值小于列表值 （字符串比较）。
    **默认取值**：不涉及。
  data.[N].affinity.required_during_scheduling_ignored_during_execution.[N].values.[N]
    array<string>    参数解释：设置节点亲和性时，填写节点标签对应的标签值
    约束限制：必须为 63 个字符或更少（可以为空），除非标签值为空，必须以字母数字字符（[a-z0-9A-Z]）开头和结尾，包含破折号（-）、下划线（_）、点（.）和字母或数字
    请参见[标签和选择算符](https://kubernetes.io/zh-cn/docs/concepts/overview/working-with-objects/labels/)
  data.[N].affinity.required_during_scheduling_ignored_during_execution.[N].weight
    integer    设置弱亲和节点的权重值，该值的取值应为0-100之间，强亲和该值为NULL，弱亲和该值可选
  data.[N].affinity.preferred_during_scheduling_ignored_during_execution.[N].key
    string    **参数解释**：亲和度描述具体信息。 该标签可以使用系统默认的标签，也可以使用自定义标签。系统默认的节点标签详情请参见[[管理节点标签](https://support.huaweicloud.com/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hc)[[管理节点标签](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0004.html#cce_10_0004__section74111324152813)](tag:hk)。
    **约束限制**：标签是键值对。有效的标签键有两个段：可选的前缀和名称，用斜杠（/）分隔。
    **取值范围**：名称段是必需的，必须小于等于 63 个字符，以字母数字字符（[a-z0-9A-Z]）开头和结尾， 带有破折号（-），下划线（_），点（ .）和之间的字母数字;前缀是可选的。如果指定，前缀必须是 DNS 子域：由点（.）分隔的一系列 DNS 标签，总共不超过 253 个字符， 后跟斜杠（/）.请参见[标签和选择算符](https://kubernetes.io/zh-cn/docs/concepts/overview/working-with-objects/labels/)
    **默认取值**：不涉及。
  data.[N].affinity.preferred_during_scheduling_ignored_during_execution.[N].operator
    string    **参数解释**：操作符
    **约束限制**：不涉及
    **取值范围**：可以设置六种匹配关系（In、NotIn、Exists、DoesNotExist、Gt、Lt）。
    
    In：亲和/反亲和对象的标签在标签值列表（values字段）中。
    NotIn：亲和/反亲和对象的标签不在标签值列表（values字段）中。
    Exists：亲和/反亲和对象存在指定标签名。
    DoesNotExist：亲和/反亲和对象不存在指定标签名。
    Gt：调度节点的标签值大于列表值 （字符串比较）。
    Lt：调度节点的标签值小于列表值 （字符串比较）。
    **默认取值**：不涉及。
  data.[N].affinity.preferred_during_scheduling_ignored_during_execution.[N].values.[N]
    array<string>    参数解释：设置节点亲和性时，填写节点标签对应的标签值
    约束限制：必须为 63 个字符或更少（可以为空），除非标签值为空，必须以字母数字字符（[a-z0-9A-Z]）开头和结尾，包含破折号（-）、下划线（_）、点（.）和字母或数字
    请参见[标签和选择算符](https://kubernetes.io/zh-cn/docs/concepts/overview/working-with-objects/labels/)
  data.[N].affinity.preferred_during_scheduling_ignored_during_execution.[N].weight
    integer    设置弱亲和节点的权重值，该值的取值应为0-100之间，强亲和该值为NULL，弱亲和该值可选
  data.[N].run_user.uid
    integer    容器启动用户的user id
  data.[N].run_user.gid
    integer    容器启动用户的group id
  data.[N].run_user.user_name
    string    容器启动用户的user name
  data.[N].run_user.group_name
    string    容器启动用户的group name
  data.[N].data_volumes.[N].category
    string    **参数解释**：notebook返回的扩展存储类型
    **参数约束**：不涉及
    - OBS：对象存储服务
    - OBSFS：并行文件存储
    - EFS：弹性文件服务
  data.[N].data_volumes.[N].mount_path
    string    **参数解释**：存储挂载至Notebook实例的目录
    **参数约束**：不涉及
  data.[N].data_volumes.[N].url
    string    **参数解释**：当category为OBS、OBSFS时，挂载存储源路径。
    **参数约束**：不涉及
  data.[N].data_volumes.[N].status
    string    **参数解释**：存储状态
    - MOUNTING: 正在挂载中；
    - MOUNTED: 已挂载成功；
    - UNMOUNTING: 正在卸载中；
    - UNMOUNTED: 已卸载完成；
    - MOUNT_FAILED: 挂载失败
    - UNMOUNT_FAILED：卸载失败；
    **参数约束**：不涉及
  data.[N].data_volumes.[N].mount_type
    string    **参数解释**：存储挂载类型，枚举类。
    **约束限制**：无限制。
    - STATIC:不支持在实例运行期间挂载以及卸载的存储
    - DYNAMIC:支持在实例运行期间挂载以及卸载的存储
  data.[N].ip
    string    **参数解释**：实例所在节点ip。
    **取值范围**：不涉及。
  data.[N].user_vpc.vpc_id
    string    **参数解释**：虚拟私有网络（VPC）ID。
    **取值范围**：不涉及。
  data.[N].user_vpc.subnet_id
    string    **参数解释**：子网ID。
    **取值范围**：不涉及。
  data.[N].user_vpc.security_group_ids.[N]
    array<string>    **参数解释**：安全组ID列表。
    **取值范围**：不涉及。
  data.[N].user_vpc.connect_cidrs
    string    **参数解释**：连接的CIDR地址列表。
    **取值范围**：不涉及。
  data.[N].user_vpc.port_id.[N]
    array<string>    **参数解释**：网卡ID。
    **取值范围**：不涉及。
  data.[N].user_vpc.port_ip
    string    **参数解释**：网卡ip。
    **取值范围**：不涉及。
  data.[N].user_vpc.nat_id
    string    **参数解释**：NAT ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  data.[N].user_vpc.eip_id
    string    **参数解释**：EIP ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  data.[N].user_id
    string    **参数解释**：用户ID。
    **取值范围**：不涉及。
  data.[N].is_need_credentials
    boolean    **参数解释**：是否需要默认创建用户secret，默认为true。
    **取值范围**：不涉及。
  data.[N].jupyter_version
    string    **参数解释**：jupyter version版本号。
    **取值范围**：不涉及。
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
  "current": 0,
  "data": [
    {
      "description": "api-test",
      "feature": "DEFAULT",
      "flavor": "modelarts.vm.cpu.free",
      "id": "f9937afa-ca78-45b6-bc12-7ecf42553c48",
      "image": {
        "id": "e1a07296-22a8-4f05-8bc8-e936c8e54090",
        "name": "notebook2.0-mul-kernel-cpu-cp36",
        "swr_path": "swr.xxxxx.com/atelier/notebook2.0-mul-kernel-cpu-cp36:3.3.2-release_v1",
        "type": "BUILD_IN"
      },
      "lease": {
        "create_at": 1638841805439,
        "duration": 3600000,
        "enable": true,
        "update_at": 1638841805439
      },
      "name": "notebook_5ee4bf0e",
      "status": "CREATING",
      "token": "58ba50c6-e8ff-245c-4840-49e51aa70737",
      "volume": {
        "capacity": 50,
        "category": "EVS",
        "mount_path": "/home/ma-user/work/",
        "ownership": "MANAGED"
      },
      "workspace_id": "0"
    },
    {
      "description": "api-test",
      "feature": "NOTEBOOK",
      "flavor": "modelarts.vm.cpu.2u",
      "id": "f9937afa-4451-42db-a76b-72d624749f66",
      "image": {
        "id": "e1a07296-22a8-4f05-8bc8-e936c8e54090",
        "name": "notebook2.0-mul-kernel-cpu-cp36",
        "swr_path": "swr.xxxxx.com/atelier/notebook2.0-mul-kernel-cpu-cp36:3.3.2-release_v1",
        "type": "BUILD_IN"
      },
      "lease": {
        "create_at": 1638841744515,
        "duration": 3600000,
        "enable": true,
        "update_at": 1638841744515
      },
      "name": "notebooks_test",
      "status": "CREATING",
      "token": "3eff13f2-3d70-5456-6dc7-e3f99f562022",
      "volume": {
        "capacity": 50,
        "category": "EVS",
        "mount_path": "/home/ma-user/work/",
        "ownership": "MANAGED"
      },
      "workspace_id": "0"
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
