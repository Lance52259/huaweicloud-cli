# ListHealthmonitors

查询健康检查列表

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/healthmonitors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    健康检查的管理状态。取值范围：true/false。默认为true；true表示开启健康检查；false表示关闭健康检查。
  --delay
    optional    integer    query    健康检查间隔，单位秒，取值范围[1，50]。
  --domain_name
    optional    string    query    健康检查时，发送的http请求的域名。仅当type为HTTP时生效。默认为空，表示使用负载均衡器的vip_address作为http请求的目的地址。以数字或字母开头，只能包含数字、字母、’-’、’.’。例如：www.huaweitest.com
  --expected_codes
    optional    string    query    期望HTTP响应状态码；默认值：“200”。取值范围：单值，例如200；列表，例如200，202；区间，例如200-204。仅当type为HTTP时生效。
    该字段为预留字段，暂未启用。
  --http_method
    optional    string    query    HTTP请求的方法；默认值：GET取值范围：GET、HEAD、POST、PUT、DELETE、TRACE、OPTIONS、CONNECT、PATCH。仅当type为HTTP时生效。
  --id
    optional    string    query    健康检查ID。
  --limit
    optional    integer    query    分页查询中每页的健康检查个数
  --marker
    optional    string    query    分页查询的起始的资源id，表示上一页最后一条查询记录的健康检查的id。不指定时表示查询第一页。
  --max_retries
    optional    integer    query    健康检查最大重试次数，取值范围[1，10]。
  --monitor_port
    optional    integer    query    健康检查端口号]。默认为空，表示使用后端云服务器的protocol_port作为健康检查的检查端口。
  --name
    optional    string    query    健康检查名称。
  --page_reverse
    optional    boolean    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
  --timeout
    optional    integer    query    健康检查超时时间，单位秒，取值范围[1，50]。
    建议该值小于delay的值。
  --type
    optional    string    query    健康检查的类型。取值范围：TCP、UDP_CONNECT、HTTP。
  --url_path
    optional    string    query    健康检查时发送的http请求路径。默认为“/”。以“/”开头。仅当type为HTTP时生效。例如：“/test”
```

## 请求示例

1. 执行 `hcloud ELB ListHealthmonitors/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListHealthmonitors/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "delay": 1,
    "domain_name": "value",
    "expected_codes": "value",
    "http_method": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "max_retries": 1,
    "monitor_port": 1,
    "name": "value",
    "page_reverse": true,
    "timeout": 1,
    "type": "value",
    "url_path": "value"
  }
}
```

```bash
hcloud ELB ListHealthmonitors/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  healthmonitors.[N].id
    string    健康检查ID
  healthmonitors.[N].project_id
    string    健康检查所在的项目ID。
  healthmonitors.[N].tenant_id
    string    健康检查所在的项目ID。
  healthmonitors.[N].name
    string    健康检查名称。
  healthmonitors.[N].admin_state_up
    boolean    健康检查的管理状态；该字段虽然支持创建、更新，但实际取值决定于后端云服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
  healthmonitors.[N].monitor_port
    integer    健康检查端口号。默认为空，表示使用后端云服务器组的端口。
  healthmonitors.[N].timeout
    integer    健康检查的超时时间。建议该值小于delay的值。
  healthmonitors.[N].type
    string    健康检查类型
  healthmonitors.[N].expected_codes
    string    期望HTTP响应状态码，指定下列值：单值，例如200；列表，例如200，202；区间，例如200-204。仅当type为HTTP时生效。该字段为预留字段，暂未启用。
  healthmonitors.[N].domain_name
    string    功能说明：健康检查测试member健康状态时，发送的http请求的域名。仅当type为HTTP时生效。使用说明：默认为空，表示使用负载均衡器的vip作为http请求的目的地址。以数字或字母开头，只能包含数字、字母、’-’、’.’。
  healthmonitors.[N].url_path
    string    健康检查请求的请求路径。以"/"开头，默认为"/"。
    支持使用字母、数字和短划线（-）、正斜线（/）、半角句号（.）、百分号（%）、半角问号（?）、井号（#）和and（&）以及扩展字符集_;~!()*[]@$^:',+
    
    使用说明：当type为HTTP/HTTPS时生效。
  healthmonitors.[N].http_method
    string    HTTP方法，可以为GET、HEAD、POST、PUT、DELETE、TRACE、OPTIONS、CONNECT、PATCH。仅当type为HTTP时生效。该字段为预留字段，暂未启用。
  healthmonitors.[N].delay
    integer    健康检查间隔，单位秒
  healthmonitors.[N].max_retries
    integer    最大重试次数
  healthmonitors.[N].pools.[N].id
    string    资源ID
  healthmonitors.[N].max_retries_down
    integer    健康检查连续失败多少次后，将后端服务器的健康检查状态由ONLINE判定为OFFLINE。取值范围：1-10。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "healthmonitors": [
    {
      "admin_state_up": true,
      "delay": 5,
      "domain_name": null,
      "expected_codes": "200",
      "http_method": "GET",
      "id": "009a475e-c7d1-4b4f-aafa-47981fd13ebe",
      "max_retries": 3,
      "max_retries_down": 3,
      "monitor_port": null,
      "name": "",
      "pools": [
        {
          "id": "f8b2282b-1a40-425e-a667-603fd41c62a7"
        }
      ],
      "project_id": "060576798a80d5762fafc01a9b5eedc7",
      "tenant_id": "060576798a80d5762fafc01a9b5eedc7",
      "timeout": 3,
      "type": "HTTPS",
      "url_path": "/"
    },
    {
      "admin_state_up": true,
      "delay": 5,
      "domain_name": null,
      "expected_codes": "200",
      "http_method": "GET",
      "id": "00d3539a-6fe2-4351-bebd-9d1648706384",
      "max_retries": 3,
      "max_retries_down": 3,
      "monitor_port": null,
      "name": "",
      "pools": [
        {
          "id": "339126de-8c65-4269-89b6-de1ba2b64a14"
        }
      ],
      "project_id": "060576798a80d5762fafc01a9b5eedc7",
      "tenant_id": "060576798a80d5762fafc01a9b5eedc7",
      "timeout": 3,
      "type": "TCP",
      "url_path": "/"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
