# ListAllVersionByVersionId

该接口可查询指定脚本ID下的所有版本，返回该名称的脚本版本列表信息。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cms/script-version-list`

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

1. 执行 `hcloud AOM ListAllVersionByVersionId/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListAllVersionByVersionId/v1 --skeleton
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
hcloud AOM ListAllVersionByVersionId/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  elements.[N].content
    string    脚本内容，脚本内容不能为空
  elements.[N].create_by
    string    创建人，比如为：张三
  elements.[N].create_time
    integer    创建时间
  elements.[N].enterprise_project_id
    string    企业项目id
  elements.[N].name
    string    脚本名称，支持数字，下划线，大小写字母 ,中文
  elements.[N].project_id
    string    租户从IAM申请到的projectid，一般为32位字符串
  elements.[N].job_reference_number
    integer    脚本版本的引用次数，脚本版本被作业引用的次数。默认是0次,引用次数为非负整数，不能出现负数
  elements.[N].script_id
    string    脚本id，根据UUID.randomUUID生成。
  elements.[N].script_language
    string    脚本语言，目前支持四种，分别是：SHELL BAT PYTHON POWER_SHELL
  elements.[N].status_desc
    integer    状态说明  0代表 未上线，1代表已上线  2代表已下线   3代表已禁用
  elements.[N].update_by
    string    修改人
  elements.[N].update_time
    integer    实体的最后更新时间戳。 注意：执行创建/修改/删除操作时，update_time将更新。
  elements.[N].version_id
    string    版本id，根据UUID.randomUUID生成。
  elements.[N].version_number
    string    脚本版本号，支持数字，下划线，大小写字母和小数点
  elements.[N].job_reference_name.[N].job_id
    string    作业ID。
  elements.[N].job_reference_name.[N].job_name
    string    作业名称。
  total_elements
    integer    查询到的结果数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "elements": [
    {
      "content": "xxxxxxx",
      "create_by": "xxxxxxxx",
      "create_time": 1660006887334,
      "enterprise_project_id": "0",
      "job_reference_name": [
        {
          "job_id": "012b43a3xxxxx684a30b52xxxx98cbe",
          "job_name": "onxx_cxxxxxxxx"
        }
      ],
      "job_reference_number": 1,
      "name": "xxxxx",
      "project_id": "2axxxxxcca548xxxxe891bxxxf",
      "script_id": "xxxxaef-dbxx-41x9-8xx2-8exxxx4e159d2",
      "script_language": "SHELL",
      "status_desc": 1,
      "update_by": "xxxxxxx",
      "update_time": 1660073752533,
      "version_id": "xxxxxxx",
      "version_number": "1.0"
    }
  ],
  "total_elements": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.31002002",
  "error_msg": "Invalid script parameter.",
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
