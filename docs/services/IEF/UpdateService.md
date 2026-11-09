# UpdateService

更新一个服务

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/edgemgr/services/{{service_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    required    string    header    铂金版实例ID
  --service_id
    required    string    path    服务ID
  --service.meta_data.labels.{*}
    optional    string    body    自定义标签属性列表
  --service.meta_data.name
    optional    string    body    服务名称，只允许英文小写字母、数字、中划线，最大长度64，英文小写字母开头，数字或小写字母结尾
  --service.spec.cluster_ip
    optional    string    body    虚拟服务IP地址
  --service.spec.external_ips.[N]
    optional    array<string>    body    外部IP列表 --- 暂不支持
  --service.spec.external_name
    optional    string    body    外部域名 --- 暂不支持
  --service.spec.ports.[N].name
    optional    string    body    服务端口必须进行命名，而且名称只允许是{protocol}-{suffix}这种格式，其中{protocol}可以是tcp、http等，IEF根据在端口上定义的协议来提供对应的路由能力。例如“name:http-0”和“name:tcp-0”是合法的端口名，“name:http2forecast”是非法的端口号。
  --service.spec.ports.[N].node_port
    optional    string    body    当spec.type=NodePort时，指定映射到物理机的端口号
  --service.spec.ports.[N].port
    optional    string    body    服务监听的端口号
  --service.spec.ports.[N].protocol
    optional    string    body    具体的协议，比如TCP
  --service.spec.ports.[N].target_port
    optional    string    body    需要转发到后端Pod的端口号
  --service.spec.selector.{*}
    optional    string    body    标签选择器，将选择具有指定Label标签的Pod作为管理范围
  --service.spec.type
    optional    string    body    服务的类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF UpdateService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF UpdateService --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "service": {
      "meta_data": {
        "labels": {
          "{*}": "value"
        },
        "name": "string"
      },
      "spec": {
        "cluster_ip": "string",
        "external_ips": [
          {}
        ],
        "external_name": "string",
        "ports": [
          {
            "name": "string",
            "node_port": "string",
            "port": "string",
            "protocol": "string",
            "target_port": "string"
          }
        ],
        "selector": {
          "{*}": "value"
        },
        "type": "string"
      }
    }
  },
  "path": {
    "project_id": "value",
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF UpdateService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service.created_at
    string    创建时间
  service.id
    string    服务ID
  service.meta_data.labels.{*}
    string    自定义标签属性列表
  service.meta_data.name
    string    服务名称，只允许英文小写字母、数字、中划线，最大长度64，英文小写字母开头，数字或小写字母结尾
  service.project_id
    string    租户ID
  service.spec.cluster_ip
    string    虚拟服务IP地址
  service.spec.external_ips.[N]
    array<string>    外部IP列表 --- 暂不支持
  service.spec.external_name
    string    外部域名 --- 暂不支持
  service.spec.ports.[N].name
    string    服务端口必须进行命名，而且名称只允许是{protocol}-{suffix}这种格式，其中{protocol}可以是tcp、http等，IEF根据在端口上定义的协议来提供对应的路由能力。例如“name:http-0”和“name:tcp-0”是合法的端口名，“name:http2forecast”是非法的端口号。
  service.spec.ports.[N].node_port
    string    当spec.type=NodePort时，指定映射到物理机的端口号
  service.spec.ports.[N].port
    string    服务监听的端口号
  service.spec.ports.[N].protocol
    string    具体的协议，比如TCP
  service.spec.ports.[N].target_port
    string    需要转发到后端Pod的端口号
  service.spec.selector.{*}
    string    标签选择器，将选择具有指定Label标签的Pod作为管理范围
  service.spec.type
    string    服务的类型
  service.updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "service": {
    "created_at": "2020-07-08 01:23:25.845332209 +0000 UTC",
    "id": "81acf9ff-de6d-4736-8d1a-f43bb058e79d",
    "meta_data": {
      "name": "service-example"
    },
    "project_id": "e78acc02d9d141eda5ca8e88fa35f6f8",
    "spec": {
      "cluster_ip": "None",
      "ports": [
        {
          "name": "http-0",
          "port": "8888",
          "protocol": "TCP",
          "target_port": "80"
        }
      ],
      "selector": {
        "app": "ief-nginx"
      }
    },
    "updated_at": "2020-07-08 01:23:25.845332209 +0000 UTC"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
