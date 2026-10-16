# ListServices

获取所有的服务详情

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    required    string    header    铂金版实例ID
  --app
    optional    string    query    按照相关的应用查询服务
  --limit
    optional    integer    query    指定分页查询每页的行数，最大为100，默认值为10。
  --name
    optional    string    query    服务名称
  --offset
    optional    integer    query    指定要查询的偏移数量，默认为0。
  --sorted
    optional    string    query    响应中查询到的服务将按照指定的字段进行排序
```

## 请求示例

1. 执行 `hcloud IEF ListServices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListServices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sorted": "value"
  }
}
```

```bash
hcloud IEF ListServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    满足条件的端点个数
  services.[N].created_at
    string    创建时间
  services.[N].id
    string    服务ID
  services.[N].meta_data.labels.{*}
    string    自定义标签属性列表
  services.[N].meta_data.name
    string    服务名称，只允许英文小写字母、数字、中划线，最大长度64，英文小写字母开头，数字或小写字母结尾
  services.[N].project_id
    string    租户ID
  services.[N].spec.cluster_ip
    string    虚拟服务IP地址
  services.[N].spec.external_ips.[N]
    array<string>    外部IP列表 --- 暂不支持
  services.[N].spec.external_name
    string    外部域名 --- 暂不支持
  services.[N].spec.ports.[N].name
    string    服务端口必须进行命名，而且名称只允许是{protocol}-{suffix}这种格式，其中{protocol}可以是tcp、http等，IEF根据在端口上定义的协议来提供对应的路由能力。例如“name:http-0”和“name:tcp-0”是合法的端口名，“name:http2forecast”是非法的端口号。
  services.[N].spec.ports.[N].node_port
    string    当spec.type=NodePort时，指定映射到物理机的端口号
  services.[N].spec.ports.[N].port
    string    服务监听的端口号
  services.[N].spec.ports.[N].protocol
    string    具体的协议，比如TCP
  services.[N].spec.ports.[N].target_port
    string    需要转发到后端Pod的端口号
  services.[N].spec.selector.{*}
    string    标签选择器，将选择具有指定Label标签的Pod作为管理范围
  services.[N].spec.type
    string    服务的类型
  services.[N].updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "services": [
    {
      "created_at": "2022-09-07 02:28:08.395511 +0000 UTC",
      "id": "3ca04e38-301d-425e-94eb-75ce7fe73efd",
      "meta_data": {
        "name": "example"
      },
      "project_id": "ed202955e111444e8ced21a1bd75fc59",
      "spec": {
        "cluster_ip": "None",
        "ports": [
          {
            "name": "http-0",
            "port": "8090",
            "protocol": "TCP",
            "target_port": "8080"
          }
        ],
        "selector": {
          "app": "example-app"
        }
      },
      "updated_at": "2022-09-07 02:28:08.395511 +0000 UTC"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
