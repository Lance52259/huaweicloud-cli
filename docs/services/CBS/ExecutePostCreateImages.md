# ExecutePostCreateImages

创建图片

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file
    required    string    body    图片文件
  --name
    required    string    body    -
  --type
    required    integer    body    图片类型：
    0：背景 最大 1920*1080
    2：图标  最大1920*1080
    图片格式：jpg，png
  --resolution_type
    optional    integer    body    横竖屏模式
    0：横屏（默认）
    1：竖屏
```

## 请求示例

1. 执行 `hcloud CBS ExecutePostCreateImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS ExecutePostCreateImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "file": "value",
    "name": "value",
    "resolution_type": 1,
    "type": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBS ExecutePostCreateImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    视频id
  id
    string    图片id
  name
    string    -
  url
    string    访问地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "f67ca522-6609-4e05-b925-a8bc9bbf0826",
  "url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/image/524b3c9b-a2fb-4665-bf05-6bd25ac16ef4.PNG?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668843687\u0026Signature=gOeTu1SQ5U7pyp%2F7qFRaa1UtUvc%3D"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0001",
  "error_msg": "在url参数中的[type]不存在或为空"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CBS.0004",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
