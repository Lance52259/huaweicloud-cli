# ListAllJobByName

该接口可查询已创建的作业，可指定作业名称和作业创建人去精确查询，返回作业列表信息。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cms/job/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --order_by_column
    required    string    body    需要排序的字段(默认为更新时间),支持字段有name,create_time,update_time。
  --sort_order
    required    string    body    排序规则(默认降序) 传入升序或降序，升序：ASC，降序：DESC。
  --enterprise_project_id
    optional    string    body    企业项目id
  --name
    optional    string    body    name为作业名称。
  --page_num
    optional    integer    body    当前页，查询的当前页，page_num为正整数，不能是0和负数，当输入参数为负数，0和大于1000，自动修正参数为1，默认值是1（用户不传，值是1）。
  --page_size
    optional    integer    body    每页显示的条数，每页查询的总条数，page_size为正整数，不能是0和负数，当输入参数为负数，0和大于101，自动修正参数为10，默认值是10（用户不传时，值是10）。
```

## 请求示例

1. 执行 `hcloud AOM ListAllJobByName/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListAllJobByName/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enterprise_project_id": "value",
    "name": "value",
    "order_by_column": "value",
    "page_num": 1,
    "page_size": 1,
    "sort_order": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM ListAllJobByName/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_elements
    integer    总数。
  elements.[N].id
    string    作业id。
  elements.[N].name
    string    作业名称。
  elements.[N].create_time
    integer    实体的创建时间戳。
  elements.[N].create_by
    string    创建人。
  elements.[N].update_time
    integer    实体的最后更新时间戳。 注意：执行创建/修改/删除操作时，update_time将更新。
  elements.[N].update_by
    string    修改人。
  elements.[N].description
    string    作业描述，最大长度为1000。
  elements.[N].enterprise_project_id
    string    企业项目id。
  elements.[N].project_id
    string    租户从IAM申请到的projectid，一般为32位字符串。
  elements.[N].steps.[N].id
    string    步骤id。
  elements.[N].steps.[N].name
    string    步骤名称。
  elements.[N].steps.[N].type
    string    步骤类型。
  elements.[N].steps.[N].input.{*}
    string    步骤参数。
  elements.[N].steps.[N].ignore_error
    boolean    是否自动忽略错误。
  elements.[N].steps.[N].description
    string    步骤说明。
  elements.[N].parameters.[N]
    array<string>    全局参数
  elements.[N].rate_control.have_rate_control
    boolean    是否分批发布，默认值是false。
  elements.[N].rate_control.time_delay
    integer    每批间隔。
  elements.[N].rate_control.max
    integer    每批支持的最大实例数。
  elements.[N].approve_info.topic_selected
    string    审批人主题选择。
  elements.[N].approve_info.need_approve
    boolean    是否审核,默认是不审核，true，false。
  elements.[N].approve_info.smn_urn_list
    string    审批主题urn集合。
  elements.[N].is_latest_version
    boolean    是否为最新版本的作业
  elements.[N].version_number
    integer    版本号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "elements": [
    {
      "approve_info": {
        "need_approve": false
      },
      "create_by": "xxxxxx",
      "create_time": 1600015045074,
      "description": "",
      "enterprise_project_id": "0",
      "id": "xxxxxx",
      "is_latest_version": true,
      "name": "xxxxxx",
      "parameters": [
        {
          "default_value": "xxxxx",
          "description": "",
          "encryption": false,
          "hint": "",
          "id": "xxxxxxx",
          "param_group": "",
          "param_name": "xxxxx",
          "param_type": "STRING",
          "quote_param": false,
          "required": true
        },
        {
          "default_value": "xxxx",
          "description": "",
          "encryption": false,
          "hint": "",
          "id": "xxxxxxxx",
          "param_group": "",
          "param_name": "xxxxx",
          "param_type": "STRING",
          "quote_param": false,
          "required": true
        },
        {
          "default_value": "{xxxxxxx}",
          "description": "",
          "encryption": false,
          "hint": "",
          "id": "xxxxxxxxxx",
          "param_group": "ecs_instance",
          "param_name": "xxxxx",
          "param_type": "HOST",
          "quote_param": false,
          "required": true
        }
      ],
      "project_id": "xxxxxxxxx",
      "rate_control": {
        "have_rate_control": false,
        "max": 0,
        "time_delay": 0
      },
      "steps": [
        {
          "description": "",
          "id": "xxxxxxxxxxx",
          "ignore_error": false,
          "input": {
            "get_instances": "{xxxxxxx}",
            "script_param": "{xxxxxxx}"
          },
          "name": "xxx",
          "type": "script"
        },
        {
          "description": "",
          "id": "xxxxxxxxxxxx",
          "ignore_error": false,
          "input": {
            "get_instances": "{xxxx}",
            "package": "{xxxx}"
          },
          "name": "file1",
          "type": "package"
        }
      ],
      "update_by": "xxxx",
      "update_time": 1600015045074,
      "version_number": 1
    }
  ],
  "total_elements": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.31003202",
  "error_msg": "job parameter invalid.",
  "http_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.31009019",
  "error_message": "auth failed.",
  "http_code": "401"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
