# CreateGaussMySqlDatabase

创建云数据库 TaurusDB实例数据库。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/databases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --databases.[N].character_set
    required    string    body    数据库使用的字符集名称，如utf8mb4、gbk。
  --databases.[N].name
    required    string    body    数据库名称,数据库名称长度可在1～64个字符之间，由字母、数字、下划线、中划线组成，中划线的累计总长度小于等于10个字符，且不能包含其他特殊字符。
  --databases.[N].comment
    optional    string    body    数据库备注,长度不能超过512个字符，不能包含回车和特殊字符!<"='>&。
  --databases.[N].users.[N].host
    optional    string    body    主机地址
  --databases.[N].users.[N].name
    optional    string    body    数据库用户名
  --databases.[N].users.[N].readonly
    optional    boolean    body    是否为只读权限：
    - true，表示只读。
    - false，表示可读写。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CreateGaussMySqlDatabase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateGaussMySqlDatabase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "databases": [
      {
        "character_set": "value",
        "comment": "value",
        "name": "value",
        "users": [
          {
            "host": "value",
            "name": "value",
            "readonly": true
          }
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB CreateGaussMySqlDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
