# BatchDeleteVolumeTags

为指定云硬盘批量删除标签。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST 01 /v2/{{project_id}}/cloudvolumes/{{volume_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    磁盘ID。
  --action
    required    string    body    操作标识，当前支持的取值如下：
    
    删除标签：delete
  --tags.[N].key
    required    string    body    标签键。
```

## 请求示例

```bash
hcloud EVS BatchDeleteVolumeTags --cli-profile=profileName --project_id=value --volume_id=value --action=value --tags.[N].key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
