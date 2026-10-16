# ListDictionary

查询字典列表

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/dictionaries`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --code
    optional    string    query    通过code进行模糊匹配查询
  --limit
    optional    string    query    每页显示的条目数量
  --name
    optional    string    query    通过name进行模糊匹配查询
  --offset
    optional    string    query    偏移量，大于等于0
  --parent_code
    optional    string    query    指定父字典编码，返回子字典列表信息，未指定时查询顶级字典列表信息
```

## 请求示例

1. 执行 `hcloud ROMA ListDictionary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListDictionary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "code": "value",
    "limit": "value",
    "name": "value",
    "offset": "value",
    "parent_code": "value"
  }
}
```

```bash
hcloud ROMA ListDictionary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数，与分页无关
  size
    integer    当前页的数量，小于等于请求里指定的limit
  dictionaries.[N].id
    string    字典ID
  dictionaries.[N].name
    string    字典名称
    - 字符集：中文、英文字母、数字、下划线和空格
    - 约束：实例下唯一
  dictionaries.[N].remark
    string    字典描述
  dictionaries.[N].code
    string    字典编码
    - 字符集：英文字母、数字、下划线和空格
    - 约束：实例下唯一
  dictionaries.[N].extend_one
    string    字典扩展字段1
    - 字符集：中文、英文字母、数字、下划线和空格
  dictionaries.[N].extend_two
    string    字典扩展字段2
    - 字符集：中文、英文字母、数字、下划线和空格
  dictionaries.[N].parent_code
    string    父字典编码,为空时代表自身就是最顶级字典
  dictionaries.[N].type
    string    字典类型
    - system: 代表系统内置字典,用户可编辑但不可删除
    - user: 代表用户创建字典
  dictionaries.[N].create_time
    string    创建时间
  dictionaries.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dictionaries": [
    {
      "code": "string",
      "create_time": "2019-12-06T06:49:04Z",
      "extend_one": "string",
      "extend_two": "string",
      "id": "string",
      "name": "string",
      "order": 0,
      "parent_code": "string",
      "remark": "string",
      "type": "system",
      "update_time": "2019-12-06T06:49:04Z"
    }
  ],
  "size": 0,
  "total": 0
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
