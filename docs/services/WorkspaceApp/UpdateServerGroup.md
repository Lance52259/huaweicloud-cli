# UpdateServerGroup

修改服务器组。
- > 修改服务器组的镜像，系统盘大小，OU信息后，已创建的服务器配置不变，新添加的服务器会使用新的配置创建。修改最大会话数后，用户接入服务器组时，会按照最新的配置进行路由计算。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/app-server-groups/{{server_group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group_id
    required    string    path    服务器组唯一标识。
  --app_type
    optional    string    body    服务器组应用类型：
    * `SESSION_DESKTOP_APP` - 会话桌面app
    * `COMMON_APP` - 普通app
  --description
    optional    string    body    服务器组描述。
  --image_id
    optional    string    body    服务器组关联的镜像ID，更新镜像ID只对组下新创建的云服务器生效。
  --image_product_id
    optional    string    body    服务器组的镜像的productId。
  --image_type
    optional    string    body    镜像类型：
    * `gold` - 云市场镜像
    * `public` - 公共镜像
    * `private` - 私有镜像
    * `shared` - 共享镜像
    * `other` - 其他
  --name
    optional    string    body    服务器组名称，名称需满足如下规则:
    1. 由中文，英文大小写，数字，_-组成，不能有空格。
    2. 长度范围1~64个字符。
  --ou_name
    optional    string    body    默认组织名称。
  --route_policy.cpu_threshold
    optional    integer    body    cpu使用率阈值，单位为%。
  --route_policy.gpu_threshold
    optional    integer    body    gpu显存使用率阈值，单位为%。
  --route_policy.max_session
    optional    integer    body    单台服务器最大的连接会话数。
  --route_policy.mem_threshold
    optional    integer    body    内存使用率阈值，单位为%。
  --server_group_status
    optional    boolean    body    服务器是否处于禁用状态：
    * `true` - 启用状态
    * `false` - 禁用状态
  --storage_mount_policy
    optional    string    body    用户访问APS的应用时，对应NAS存储目录在APS上的挂载策略。
    * `USER` - 仅挂载个人目录。
    * `SHARE` - 仅挂载共享目录。
    * `ANY` - 挂载目录不做限制(个人和共享NAS存储目录都会自动挂载)。
  --system_disk_size
    optional    integer    body    磁盘容量，单位GB。
  --system_disk_type
    optional    string    body    磁盘类型，获取可用磁盘类型详见接口磁盘管理ListVolumeType。
    * `ESSD` - 极速型SSD
    * `SSD` - 超高IO
    * `GPSSD` - 通用型SSD
    * `SAS` - 高IO
    * `SATA` - 普通IO
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp UpdateServerGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp UpdateServerGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_type": "SESSION_DESKTOP_APP",
    "description": "XXX公司 软件开发应用服务器组",
    "image_id": "a6ea73e0-9f4b-11ec-b909-0242ac120002",
    "image_product_id": "a6ea73e0-9f4b-11ec-b909-0242ac120002",
    "image_type": "private",
    "name": "流程开发应用服务器组",
    "ou_name": "wksappusers",
    "route_policy": {
      "cpu_threshold": 85,
      "gpu_threshold": 85,
      "max_session": 2,
      "mem_threshold": 85
    },
    "server_group_status": true,
    "storage_mount_policy": "ANY",
    "system_disk_size": 10,
    "system_disk_type": "SSD"
  },
  "path": {
    "project_id": "value",
    "server_group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp UpdateServerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
