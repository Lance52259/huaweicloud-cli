# UpdateEdgeApplicationVersion

修改应用版本

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/v2x-edge-apps/{{edge_app_id}}/versions/{{version}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和连接符（-）的组合，长度36。
  --edge_app_id
    required    string    path    **参数说明**：用户自定义应用唯一ID。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）、美元符号（$）的组合。
  --version
    required    string    path    **参数说明**：应用版本，应用内版本唯一。
  --container_settings.image_url
    required    string    body    **参数说明**：镜像存储地址。
  --args
    optional    object    body    **参数说明**：启动参数。
  --command
    optional    object    body    **参数说明**：启动命令。
  --container_settings.configs.container_port_list.[N].container_port
    optional    integer    body    **参数说明**：构成一堆映射的容器端口。
  --container_settings.configs.container_port_list.[N].host_ip
    optional    string    body    **参数说明**：对应网卡地址。
  --container_settings.configs.container_port_list.[N].host_port
    optional    integer    body    **参数说明**：构成一对映射的物理机对应网卡端口。
  --container_settings.configs.host_network
    optional    boolean    body    **参数说明**：是否使用主机网络模式。
  --container_settings.configs.privileged
    optional    boolean    body    **参数说明**：开启容器特权模式。
  --container_settings.configs.restart_policy
    optional    string    body    **参数说明**：重启策略，容器执行健康检查后失败后的策略。
  --container_settings.envs
    optional    object    body    **参数说明**：环境变量。
  --container_settings.ext_devices.[N].cgroup_permissions
    optional    string    body    **参数说明**：只读，默认MRW。
  --container_settings.ext_devices.[N].destination
    optional    string    body    **参数说明**：卷挂载路径。
  --container_settings.ext_devices.[N].source
    optional    string    body    **参数说明**：源路径。
  --container_settings.resources.limits.cpu
    optional    number    body    **参数说明**：cpu个数。
  --container_settings.resources.limits.gpu
    optional    number    body    **参数说明**：gpu个数。
  --container_settings.resources.limits.memory
    optional    number    body    **参数说明**：内存大小。
  --container_settings.resources.limits.npu
    optional    number    body    **参数说明**：npu个数。
  --container_settings.resources.requests.cpu
    optional    number    body    **参数说明**：cpu个数。
  --container_settings.resources.requests.gpu
    optional    number    body    **参数说明**：gpu个数。
  --container_settings.resources.requests.memory
    optional    number    body    **参数说明**：内存大小。
  --container_settings.resources.requests.npu
    optional    number    body    **参数说明**：npu个数。
  --container_settings.volumes.[N].destination
    optional    string    body    **参数说明**：卷挂载路径。
  --container_settings.volumes.[N].name
    optional    string    body    **参数说明**：卷名称。
  --container_settings.volumes.[N].read_only
    optional    boolean    body    **参数说明**：只读，默认只读。
  --container_settings.volumes.[N].source
    optional    string    body    **参数说明**：源路径。
  --container_settings.volumes.[N].type
    optional    string    body    **参数说明**：挂载类型。
  --description
    optional    string    body    **参数说明**：应用描述。
    
    **取值范围**：只允许中文、字母、数字、下划线（_）、中文分号（；）、中文冒号（：）、中文问号（？）、中文感叹号（！）中文逗号（，）、中文句号（。）、英文引号（;）、英文冒号（:）、英文逗号（,）、英文句号（.）、英文问号（?）、英文感叹号（!）、顿号（、）、连接符（-）的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRIS UpdateEdgeApplicationVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS UpdateEdgeApplicationVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "args": [],
    "command": [],
    "container_settings": {
      "configs": {
        "container_port_list": [
          {
            "container_port": 1,
            "host_ip": "string",
            "host_port": 5678
          }
        ],
        "host_network": true,
        "privileged": true,
        "restart_policy": "Never"
      },
      "envs": {},
      "ext_devices": [
        {
          "cgroup_permissions": "string",
          "destination": "/destination",
          "source": "/source"
        }
      ],
      "image_url": "string",
      "resources": {
        "limits": {
          "cpu": 0,
          "gpu": 0,
          "memory": 0,
          "npu": 0
        },
        "requests": {
          "cpu": 0,
          "gpu": 0,
          "memory": 0,
          "npu": 0
        }
      },
      "volumes": [
        {
          "destination": "/destination",
          "name": "string",
          "read_only": true,
          "source": "/source",
          "type": "LOG"
        }
      ]
    },
    "description": "this is a test app version"
  },
  "path": {
    "edge_app_id": "value",
    "project_id": "value",
    "version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRIS UpdateEdgeApplicationVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  edge_app_id
    string    **参数说明**：用户自定义应用唯一ID。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）、美元符号（$）的组合。
  version
    string    **参数说明**：应用版本。
  description
    string    **参数说明**：应用描述。
    
    **取值范围**：只允许中文、字母、数字、下划线（_）、中文分号（；）、中文冒号（：）、中文问号（？）、中文感叹号（！）中文逗号（，）、中文句号（。）、英文引号（;）、英文冒号（:）、英文逗号（,）、英文句号（.）、英文问号（?）、英文感叹号（!）、顿号（、）、连接符（-）的组合。
  created_time
    string    **参数说明**：创建时间。
  last_modified_time
    string    **参数说明**：最后一次修改时间。
  state
    string    **参数说明**：应用版本状态。
    
    **取值范围**：
    
    - DRAFT：草稿
    
    - PUBLISHED：发布
    
    - OFF_SHELF：下线
  command.[N]
    array<string>    **参数说明**：启动命令。
  args.[N]
    array<string>    **参数说明**：启动参数。
  container_settings.configs.privileged
    boolean    **参数说明**：开启容器特权模式。
  container_settings.configs.host_network
    boolean    **参数说明**：是否使用主机网络模式。
  container_settings.configs.restart_policy
    string    **参数说明**：重启策略，容器执行健康检查后失败后的策略。
  container_settings.configs.container_port_list.[N].container_port
    integer    **参数说明**：构成一堆映射的容器端口。
  container_settings.configs.container_port_list.[N].host_port
    integer    **参数说明**：构成一对映射的物理机对应网卡端口。
  container_settings.configs.container_port_list.[N].host_ip
    string    **参数说明**：对应网卡地址。
  container_settings.image_url
    string    **参数说明**：镜像存储地址。
  container_settings.envs
    object    **参数说明**：环境变量。
  container_settings.volumes.[N].name
    string    **参数说明**：卷名称。
  container_settings.volumes.[N].type
    string    **参数说明**：挂载类型。
  container_settings.volumes.[N].source
    string    **参数说明**：源路径。
  container_settings.volumes.[N].destination
    string    **参数说明**：卷挂载路径。
  container_settings.volumes.[N].read_only
    boolean    **参数说明**：只读，默认只读。
  container_settings.resources.limits.cpu
    number    **参数说明**：cpu个数。
  container_settings.resources.limits.memory
    number    **参数说明**：内存大小。
  container_settings.resources.limits.gpu
    number    **参数说明**：gpu个数。
  container_settings.resources.limits.npu
    number    **参数说明**：npu个数。
  container_settings.resources.requests.cpu
    number    **参数说明**：cpu个数。
  container_settings.resources.requests.memory
    number    **参数说明**：内存大小。
  container_settings.resources.requests.gpu
    number    **参数说明**：gpu个数。
  container_settings.resources.requests.npu
    number    **参数说明**：npu个数。
  container_settings.ext_devices.[N].source
    string    **参数说明**：源路径。
  container_settings.ext_devices.[N].destination
    string    **参数说明**：卷挂载路径。
  container_settings.ext_devices.[N].cgroup_permissions
    string    **参数说明**：只读，默认MRW。
  publish_time
    string    **参数说明**：发布时间。
  off_shelf_time
    string    **参数说明**：下线时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "2020-05-28T11:31:29.740Z",
  "description": "hello",
  "edge_app_id": "12617852507412065303014562034843",
  "last_modified_time": "2020-05-28T11:31:29.740Z",
  "off_shelf_time": "2020-05-28T11:31:29.740Z",
  "state": "DRAFT",
  "version": "1.0.2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
