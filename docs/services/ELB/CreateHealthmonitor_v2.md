# CreateHealthmonitor

给后端云服务器组添加健康检查

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/elb/healthmonitors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --healthmonitor.delay
    required    integer    body    健康检查间隔
  --healthmonitor.max_retries
    required    integer    body    最大重试次数
  --healthmonitor.pool_id
    required    string    body    健康检查关联的后端云服务器组ID
  --healthmonitor.timeout
    required    integer    body    健康检查的超时时间。建议该值小于delay的值。
  --healthmonitor.type
    required    string    body    健康检查类型
  --healthmonitor.admin_state_up
    optional    boolean    body    健康检查的管理状态；该字段虽然支持创建、更新，但实际取值决定于后端云服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
  --healthmonitor.domain_name
    optional    string    body    功能说明：健康检查测试member健康状态时，发送的http请求的域名。仅当type为HTTP时生效。使用说明：默认为空，表示使用负载均衡器的vip作为http请求的目的地址。以数字或字母开头，只能包含数字、字母、’-’、’.’。
  --healthmonitor.expected_codes
    optional    string    body    期望HTTP响应状态码，指定下列值：单值，例如200；列表，例如200，202；区间，例如200-204。仅当type为HTTP时生效。该字段为预留字段，暂未启用。
  --healthmonitor.http_method
    optional    string    body    HTTP方法，可以为GET、HEAD、POST、PUT、DELETE、TRACE、OPTIONS、CONNECT、PATCH。仅当type为HTTP时生效。该字段为预留字段，暂未启用。
  --healthmonitor.monitor_port
    optional    integer    body    健康检查端口号。默认为空，表示使用后端云服务器组的端口。
  --healthmonitor.name
    optional    string    body    健康检查名称。
  --healthmonitor.tenant_id
    optional    string    body    健康检查所在的项目ID。
  --healthmonitor.url_path
    optional    string    body    健康检查请求的请求路径。以"/"开头，默认为"/"。
    支持使用字母、数字和短划线（-）、正斜线（/）、半角句号（.）、百分号（%）、半角问号（?）、井号（#）和and（&）以及扩展字符集_;~!()*[]@$^:',+
    
    使用说明：当type为HTTP/HTTPS时生效。
```

## 请求示例

1. 执行 `hcloud ELB CreateHealthmonitor/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateHealthmonitor/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "healthmonitor": {
      "admin_state_up": true,
      "delay": 1,
      "domain_name": "value",
      "expected_codes": "value",
      "http_method": "value",
      "max_retries": 1,
      "monitor_port": 1,
      "name": "value",
      "pool_id": "value",
      "tenant_id": "value",
      "timeout": 1,
      "type": "value",
      "url_path": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CreateHealthmonitor/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  healthmonitor.id
    string    健康检查ID
  healthmonitor.project_id
    string    健康检查所在的项目ID。
  healthmonitor.tenant_id
    string    健康检查所在的项目ID。
  healthmonitor.name
    string    健康检查名称。
  healthmonitor.admin_state_up
    boolean    健康检查的管理状态；该字段虽然支持创建、更新，但实际取值决定于后端云服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
  healthmonitor.monitor_port
    integer    健康检查端口号。默认为空，表示使用后端云服务器组的端口。
  healthmonitor.timeout
    integer    健康检查的超时时间。建议该值小于delay的值。
  healthmonitor.type
    string    健康检查类型
  healthmonitor.expected_codes
    string    期望HTTP响应状态码，指定下列值：单值，例如200；列表，例如200，202；区间，例如200-204。仅当type为HTTP时生效。该字段为预留字段，暂未启用。
  healthmonitor.domain_name
    string    功能说明：健康检查测试member健康状态时，发送的http请求的域名。仅当type为HTTP时生效。使用说明：默认为空，表示使用负载均衡器的vip作为http请求的目的地址。以数字或字母开头，只能包含数字、字母、’-’、’.’。
  healthmonitor.url_path
    string    健康检查请求的请求路径。以"/"开头，默认为"/"。
    支持使用字母、数字和短划线（-）、正斜线（/）、半角句号（.）、百分号（%）、半角问号（?）、井号（#）和and（&）以及扩展字符集_;~!()*[]@$^:',+
    
    使用说明：当type为HTTP/HTTPS时生效。
  healthmonitor.http_method
    string    HTTP方法，可以为GET、HEAD、POST、PUT、DELETE、TRACE、OPTIONS、CONNECT、PATCH。仅当type为HTTP时生效。该字段为预留字段，暂未启用。
  healthmonitor.delay
    integer    健康检查间隔，单位秒
  healthmonitor.max_retries
    integer    最大重试次数
  healthmonitor.pools.[N].id
    string    资源ID
  healthmonitor.max_retries_down
    integer    健康检查连续失败多少次后，将后端服务器的健康检查状态由ONLINE判定为OFFLINE。取值范围：1-10。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "healthmonitor": {
    "admin_state_up": true,
    "delay": 10,
    "domain_name": "www.test.com",
    "expected_codes": "200",
    "http_method": "GET",
    "id": "2dca3867-98c5-4cde-8f2c-b89ae6bd7e36",
    "max_retries": 10,
    "max_retries_down": 3,
    "monitor_port": 112,
    "name": "",
    "pools": [
      {
        "id": "bb44bffb-05d9-412c-9d9c-b189d9e14193"
      }
    ],
    "project_id": "145483a5107745e9b3d80f956713e6a3",
    "tenant_id": "145483a5107745e9b3d80f956713e6a3",
    "timeout": 10,
    "type": "HTTP",
    "url_path": "/"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
