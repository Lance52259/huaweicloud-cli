# ListPackages

查询当前租户的习题库列表

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`POST /v1/assemble/package/list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --filter.name
    optional    string    body    需查询的习题库名称
  --filter.tag_names.[N]
    optional    array<string>    body    标签名称列表
  --page_size
    optional    integer    body    每页数量
  --start_index
    optional    integer    body    起始页
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Classroom ListPackages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Classroom ListPackages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "filter": {
      "name": "string",
      "tag_names": [
        {}
      ]
    },
    "page_size": 0,
    "start_index": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Classroom ListPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    习题库数量
  data.[N].id
    string    习题库id
  data.[N].name
    string    习题库名称
  data.[N].tag_name
    string    标签名称
  data.[N].school
    string    学习名称
  data.[N].teacher_name
    string    教师名称
  data.[N].order_count
    integer    租户习题库编号
  data.[N].image_url
    string    背景图url
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "id": "57a26ffb35a011ed8895fa163eb30021",
      "image_url": null,
      "name": "test1",
      "order_count": 1,
      "school": "school",
      "tag_name": "数据结构",
      "teacher_name": "teacher"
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
