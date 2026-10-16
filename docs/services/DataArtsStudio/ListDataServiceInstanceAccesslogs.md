# ListDataServiceInstanceAccesslogs

查询数据服务集群访问日志列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/instances/{{instance_id}}/accesslog`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --instance_id
    required    string    path    集群ID编号。
  --is_api
    optional    boolean    query    是否查询API的访问日志，true表示查询API的访问日志，false表示查询应用的访问日志。
```

## 请求示例

```bash
hcloud DataArtsStudio ListDataServiceInstanceAccesslogs --cli-profile=profileName --project_id=value --workspace=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  number
    integer    访问日志数量。
  records.[N].id
    string    集群ID。
  records.[N].request_id
    string    请求ID。
  records.[N].api_id
    string    API ID。
  records.[N].api_name
    string    API名称。
  records.[N].app_id
    string    APP ID。
  records.[N].app_name
    string    APP名称。
  records.[N].access_time
    integer    访问时间。
  records.[N].duration
    integer    访问时长。
  records.[N].status_code
    string    状态码。
  records.[N].error_code
    string    错误码。
  records.[N].error_message
    string    错误信息。
  records.[N].detail
    string    日志详情。
  records.[N].in_flow_size
    integer    输入流量大小。
  records.[N].out_flow_size
    integer    输出流量大小。
  records.[N].out_total_size
    integer    输出数据条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "number": 1,
  "records": [
    {
      "access_time": 1720440166661,
      "api_id": "71a96065c1e0bf11d0914c0658951246",
      "api_name": "iam_post_query",
      "app_id": null,
      "app_name": null,
      "detail": "__________Verification information________\nAPI authentication verification: completed.\nApp authentication verification: completed.\nAccess permission authentication: completed.\n\n___________Parameter information__________\n[path parameter]:\n\n[header parameter]:\nx-language : en-us\naccept : */*\n\n[query  parameter]:\na : 1\n[body  parameter]:\n\n______________SQL information_______________\nSELECT \"bt_col1\" AS \"bt_col1\",\"bt_col2\" AS \"bt_col2\",\"coll\" AS \"coll\",\"bool\" AS \"bool\",\"dfgh\" AS \"dfgh\",\"dai\" AS \"dai\",\"b1\" AS \"b1\",\"b2\" AS \"b2\",\"ct_col1\" AS \"ct_col1\",\"id\" AS \"id\",\"col2\" AS \"col2\",\"col1\" AS \"col1\",\"ct_col6\" AS \"ct_col6\",\"a\" AS \"a\",\"ct_col7\" AS \"ct_col7\",\"b\" AS \"b\",\"ct_col8\" AS \"ct_col8\",\"c\" AS \"c\",\"ct_col9\" AS \"ct_col9\",\"set\" AS \"set\",\"ct_col2\" AS \"ct_col2\",\"d\" AS \"d\",\"ct_col3\" AS \"ct_col3\",\"ct_col4\" AS \"ct_col4\",\"ct_col5\" AS \"ct_col5\",\"m\" AS \"m\",\"a1\" AS \"a1\",\"dfga\" AS \"dfga\",\"bt_col31\" AS \"bt_col31\",\"bt_col11\" AS \"bt_col11\",\"vbg\" AS \"vbg\",\"da\" AS \"da\",\"bt_col3\" AS \"bt_col3\",\"bt_col4\" AS \"bt_col4\" FROM \"public\".\"dws_all_char_type\" WHERE \"a\" = 1 limit 100 offset 0\n\n",
      "duration": 33,
      "error_code": null,
      "error_message": null,
      "id": "00006e83b668b67defff1259962909740634112",
      "in_flow_size": 14051,
      "out_flow_size": 416,
      "out_total_size": 5,
      "request_id": "1259962909740634112",
      "status_code": "200"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
