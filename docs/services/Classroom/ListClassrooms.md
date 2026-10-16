# ListClassrooms

获取当前用户的课堂列表，课堂课表分为我创建的课堂，我加入的课堂以及所有课堂，支持分页查询。

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v3/classrooms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每页包含的信息记录数
  --offset
    optional    integer    query    信息记录的起始编号
  --query_type
    optional    string    query    查询的课堂类别，默认查询所有的课堂。 取值范围： create：只查询当前用户创建的课堂。 attend：只查询当前用户加入的课堂。 all：查询当前用户所有的课堂。
```

## 请求示例

```bash
hcloud Classroom ListClassrooms --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  classrooms.[N].classroom_id
    string    课堂ID
  classrooms.[N].name
    string    课堂名称
  classrooms.[N].description
    string    课堂描述
  classrooms.[N].credit
    number    课堂学分
  classrooms.[N].status
    string    课堂当前的状态，normal：课堂处于正常状态，archive：课堂已归档
  total
    integer    课堂总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "classrooms": [
    {
      "classroom_id": "0632910a5115448da1eb92202592fa24",
      "credit": 1.5,
      "description": "这是第一个课堂",
      "name": "Java高级编程",
      "status": "normal"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CM.0003",
  "error_msg": "请求参数有误"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CM.0001",
  "error_msg": "请求被拒绝访问"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CM.0000",
  "error_msg": "服务内部错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
