# ShowEdgeApplicationVersion

查询应用版本

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/v2x-edge-apps/{{edge_app_id}}/versions/{{version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
```

## 请求示例

```bash
hcloud DRIS ShowEdgeApplicationVersion --cli-profile=profileName --project_id=value --edge_app_id=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  "args": [
    "tets"
  ],
  "command": [
    "tets"
  ],
  "container_settings": {
    "configs": {
      "container_port_list": [
        {
          "container_port": 2656,
          "host_ip": "1.1.1.1",
          "host_port": 2656
        }
      ],
      "host_network": true,
      "privileged": false,
      "restart_policy": "Always"
    },
    "envs": {
      "test": "test"
    },
    "image_url": "/sfwevwefw",
    "resources": {
      "limits": {
        "cpu": 2,
        "gpu": 2,
        "memory": 2,
        "npu": 2
      },
      "requests": {
        "cpu": 4,
        "gpu": 4,
        "memory": 4,
        "npu": 4
      }
    },
    "volumes": [
      {
        "destination": "/iot/opt/test",
        "name": "config",
        "read_only": false,
        "source": "/iot/opt/test",
        "type": "LOG"
      }
    ]
  },
  "created_time": "2020-05-28T11:31:29.740Z",
  "description": "hello",
  "edge_app_id": "14414341626215826433476361010249",
  "last_modified_time": "2020-05-28T11:31:29.740Z",
  "off_shelf_time": "2020-05-28T11:31:29.740Z",
  "publish_time": "2020-05-28T11:31:29.740Z",
  "state": "DRAFT",
  "version": "1.0.2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
