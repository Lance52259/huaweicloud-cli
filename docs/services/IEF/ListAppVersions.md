# ListAppVersions

查询应用模板版本列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/apps/{{app_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --app_id
    required    string    path    应用模板ID
  --limit
    optional    string    query    每页显示的条目数量，取值范围1~1000，默认为1000
  --offset
    optional    string    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

1. 执行 `hcloud IEF ListAppVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListAppVersions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "app_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud IEF ListAppVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    应用版本ID
  versions.[N].version
    string    应用版本号
  versions.[N].created_at
    string    创建时间
  versions.[N].updated_at
    string    更新时间
    只有更新后才会出现该字段
  versions.[N].project_id
    string    项目ID
  versions.[N].image_url
    string    镜像存储地址
  versions.[N].envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  versions.[N].envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  versions.[N].envs.[N].value_from.secret.name
    string    密钥的名称
  versions.[N].envs.[N].value_from.secret.key
    string    密钥的属性名
  versions.[N].envs.[N].value_from.configmap.name
    string    配置项的名称
  versions.[N].envs.[N].value_from.configmap.key
    string    配置项的属性名
  versions.[N].envs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。
  versions.[N].volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  versions.[N].volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  versions.[N].volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  versions.[N].volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  versions.[N].volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  versions.[N].volumes.[N].default_mode
    integer    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  versions.[N].configs.privileged
    boolean    默认为false，表示是否开启特权模式
  versions.[N].configs.run_as_user
    integer    容器运行用户ID，输入范围为0~65534的整数
  versions.[N].configs.host_network
    boolean    默认为true，其中true表示主机网络，而false表示端口映射
  versions.[N].configs.restart_policy
    string    应用实例重启模式：
    - Always：当容器终止退出后，总是重启容器
    - Onfailure：容器异常退出（退出码非0）时才重启容器
    - Never：容器终止退出后，不重启容器
  versions.[N].configs.ports.[N].container_port
    integer    构成一堆映射的容器端口
  versions.[N].configs.ports.[N].host_port
    integer    构成一对映射的物理机对应网卡端口
  versions.[N].configs.ports.[N].host_ip
    string    对应网卡地址
  versions.[N].configs.host_pid
    boolean    应用实例是否与主机共PID命名空间，默认值false
  versions.[N].configs.dns_policy
    string    应用实例DNS策略，可选值Default、ClusterFirst、ClusterFirstWithHostNet，默认为Default。应用实例启用主机网络时只能选填Default、ClusterFirstWithHostNet，不启用主机网络时只能选填Default、ClusterFirst
  versions.[N].resources.limits.cpu
    number    cpu核数，大于等于0.01，最大1000；请求不需要带单位
  versions.[N].resources.limits.memory
    number    内存大小，单位兆，大于等于0.01，最大1024000。注意：内存的limits值最小为4；请求不需要带单位
  versions.[N].resources.limits.gpu
    number    Gpu显存大小，单位兆，大于等于0.01，最大1024000；请求不需要带单位
  versions.[N].resources.limits.npu
    integer    Npu个数，大于0，最大1000；请求不需要带单位
  versions.[N].resources.requests.cpu
    number    cpu核数，大于等于0.01，最大1000；请求不需要带单位
  versions.[N].resources.requests.memory
    number    内存大小，单位兆，大于等于0.01，最大1024000。注意：内存的limits值最小为4；请求不需要带单位
  versions.[N].resources.requests.gpu
    number    Gpu显存大小，单位兆，大于等于0.01，最大1024000；请求不需要带单位
  versions.[N].resources.requests.npu
    integer    Npu个数，大于0，最大1000；请求不需要带单位
  versions.[N].arch
    string    架构
  versions.[N].command.[N]
    array<string>    启动命令
  versions.[N].args.[N]
    array<string>    参数
  versions.[N].liveness_probe.exec_command
    string    执行探测的命令行命令，长度1-10240内的字符串
  versions.[N].liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  versions.[N].liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  versions.[N].liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  versions.[N].liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  versions.[N].liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  versions.[N].liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  versions.[N].readiness_probe.exec_command
    string    执行探测的命令行命令，长度1-10240内的字符串
  versions.[N].readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  versions.[N].readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  versions.[N].readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  versions.[N].readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  versions.[N].readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  versions.[N].readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  versions.[N].npu_type
    string    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 不填表示为D310类型。
  count
    integer    满足条件的应用版本个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "versions": [
    {
      "configs": {
        "host_network": true,
        "privileged": false,
        "restart_policy": "Always"
      },
      "created_at": "2018-07-26T07:31:29+08:00",
      "envs": [],
      "id": "bc35aaff-bdd8-49e8-ace0-a25be2b09380",
      "image_url": "busybox:latest",
      "liveness_probe": null,
      "npu_type": "",
      "project_id": "{project_id}",
      "readiness_probe": null,
      "resources": {
        "limits": {
          "cpu": 1,
          "memory": 512
        },
        "requests": {
          "cpu": 0.25,
          "memory": 512
        }
      },
      "updated_at": null,
      "version": "v1",
      "volumes": []
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
