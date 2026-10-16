# ListAllScriptByName

该接口是脚本主页查询，可指定脚本名称和脚本创建人进行精确查询，返回包含脚本基本信息的列表数据。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cms/script/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --order_by_column
    required    string    body    需要排序的字段(默认为更新时间),支持字段有name,create_time和update_time。
  --script_id
    required    string    body    版本管理时需要查询的脚本id。
  --sort_order
    required    string    body    排序规则(默认降序) 传入升序或降序，升序：ASC，降序：DESC。
  --create_by
    optional    string    body    创建人，默认按照创建人搜索脚本。
  --enterprise_project_id
    optional    string    body    企业项目id，根据企业项目id搜索。
  --is_default
    optional    string    body    查询规则，如果是类型为default，则为模糊查询和脚本管理主页展示，no_default为版本管理。
  --name
    optional    string    body    查询接收的参数，版本管理时，name为脚本名称（版本管理查询时name不能为空），脚本管理页面查询时，name为接收模糊查询的参数，name是null，表示查询所有默认脚本。
  --page_num
    optional    integer    body    page_num为正整数。
  --page_size
    optional    integer    body    每页显示的条数，默认值是10。
  --project_id
    optional    string    body    项目id。
```

## 请求示例

1. 执行 `hcloud AOM ListAllScriptByName/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListAllScriptByName/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "create_by": "value",
    "enterprise_project_id": "value",
    "is_default": "value",
    "name": "value",
    "order_by_column": "value",
    "page_num": 1,
    "page_size": 1,
    "project_id": "value",
    "script_id": "value",
    "sort_order": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM ListAllScriptByName/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  elements.[N].approve_info.topic_selected
    string    审批人主题选择。
  elements.[N].approve_info.need_approve
    boolean    是否审核,默认是不审核，true，false。
  elements.[N].approve_info.smn_urn_list
    string    审批主题urn集合。
  elements.[N].create_by
    string    创建人，比如为：张三
  elements.[N].create_time
    integer    创建时间
  elements.[N].description
    string    脚本描述，脚本描述,对脚本进行描述，最大长度为1000
  elements.[N].enterprise_project_id
    string    企业项目id
  elements.[N].id
    string    脚本id，根据UUID.randomUUID生成。
  elements.[N].name
    string    脚本名称，支持数字，下划线，大小写字母 ,中文
  elements.[N].online_exist_status
    boolean    脚本中是否有已上线的版本，true表示有已上线的版本，false表示没有已上线的版本
  elements.[N].online_id
    string    已上线版本id
  elements.[N].project_id
    string    租户从IAM申请到的projectid，一般为32位字符串
  elements.[N].rate_control.have_rate_control
    boolean    是否分批发布，默认值是false。
  elements.[N].rate_control.time_delay
    integer    每批间隔。
  elements.[N].rate_control.max
    integer    每批支持的最大实例数。
  elements.[N].script_language
    string    脚本语言，目前支持四种，分别是：SHELL BAT PYTHON POWER_SHELL
  elements.[N].update_by
    string    修改人
  elements.[N].update_time
    integer    实体的最后更新时间戳。 注意：执行创建/修改/删除操作时，update_time将更新。
  total_elements
    integer    查询到的结果数量。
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
      "create_by": "chenkaiyuan",
      "create_time": 1600076223389,
      "description": "fassfa",
      "enterprise_project_id": "0",
      "id": "xxxxxxxxxxxxxxxxxxx",
      "name": "awffawsafws",
      "online_exist_status": false,
      "project_id": "xxxxxxxxxxxxxxxxxxx",
      "rate_control": {
        "have_rate_control": false,
        "max": 0,
        "time_delay": 0
      },
      "script_language": "SHELL",
      "update_by": "xxxx",
      "update_time": 1600076223389
    }
  ],
  "total_elements": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.31002002",
  "error_message": "Invalid script parameter.",
  "http_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.31009011",
  "error_msg": "auth failed.",
  "http_code": 401
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.31002005",
  "error_msg": "script internal server error.",
  "http_code": 500
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
