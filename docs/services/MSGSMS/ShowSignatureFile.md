# ShowSignatureFile

该接口用于用户查询上传的文件信息。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/msgsms/upload-files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_id
    required    string    query    营业执照ID
```

## 请求示例

```bash
hcloud MSGSMS ShowSignatureFile --cli-profile=profileName --project_id=value --file_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_id
    string    文件ID
  file_name
    string    文件名称
  file_ref
    integer    文件引用
  file_size
    integer    文件大小
  file_type
    integer    文件类型
  module_type
    integer    模块类型
  operator
    string    操作人
  file_desc
    string    描述
  update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
