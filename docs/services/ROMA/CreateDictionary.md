# CreateDictionary

创建字典

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/dictionaries`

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
    required    string    body    字典编码
    - 字符集：英文字母、数字、下划线和空格
    - 约束：实例下唯一
  --name
    required    string    body    字典名称
    - 字符集：中文、英文字母、数字、下划线和空格
    - 约束：实例下唯一
  --extend_one
    optional    string    body    字典扩展字段1
    - 字符集：中文、英文字母、数字、下划线和空格
  --extend_two
    optional    string    body    字典扩展字段2
    - 字符集：中文、英文字母、数字、下划线和空格
  --order
    optional    integer    body    字典排序，值越小顺序越靠前
  --parent_code
    optional    string    body    父字典编码,为空时代表自身就是最顶级字典
  --remark
    optional    string    body    字典描述
```

## 请求示例

1. 执行 `hcloud ROMA CreateDictionary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateDictionary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "code": "value",
    "extend_one": "value",
    "extend_two": "value",
    "name": "value",
    "order": 1,
    "parent_code": "value",
    "remark": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA CreateDictionary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    字典ID
  name
    string    字典名称
    - 字符集：中文、英文字母、数字、下划线和空格
    - 约束：实例下唯一
  remark
    string    字典描述
  code
    string    字典编码
    - 字符集：英文字母、数字、下划线和空格
    - 约束：实例下唯一
  extend_one
    string    字典扩展字段1
    - 字符集：中文、英文字母、数字、下划线和空格
  extend_two
    string    字典扩展字段2
    - 字符集：中文、英文字母、数字、下划线和空格
  parent_code
    string    父字典编码,为空时代表自身就是最顶级字典
  type
    string    字典类型
    - system: 代表系统内置字典,用户可编辑但不可删除
    - user: 代表用户创建字典
  create_time
    string    创建时间
  update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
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
