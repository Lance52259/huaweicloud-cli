# ShowPackageDetail

查询单个习题库详情

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v1/assemble/package/{{package_id}}/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --package_id
    required    string    path    需查询的习题库id
```

## 请求示例

```bash
hcloud Classroom ShowPackageDetail --cli-profile=profileName --package_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    习题库id
  name
    string    习题库名称
  tag_name
    string    标签名称
  school
    string    学习名称
  teacher_name
    string    教师名称
  order_count
    integer    租户习题库编号
  image_url
    string    背景图url
  description
    string    习题库描述
  exercise_cnt
    integer    习题库里的习题数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "desc",
  "exercise_cnt": 1,
  "id": "57a26ffb35a011ed8895fa163eb30021",
  "image_url": null,
  "name": "test1",
  "order_count": 1,
  "school": "school",
  "tag_name": "数据结构",
  "teacher_name": "teacher"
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
