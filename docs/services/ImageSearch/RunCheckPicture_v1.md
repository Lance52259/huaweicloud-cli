# RunCheckPicture

通过图片路径查询索引库中对应图片是否存在。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{instance_name}}/image/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_name
    required    string    path    实例名称。
  --path
    optional    string    body    图片URL路径，作为图片库中索引图片的ID。
```

## 请求示例

```bash
hcloud ImageSearch RunCheckPicture/v1 --cli-profile=profileName --project_id=value --instance_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  exist
    string    调用成功时表示调用结果。  调用失败时无此字段。
    
    - true表示图像索引库中存在查询的图片。
    
    - false表示图像索引库中不存在查询的图片。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "exist": "true"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IS.0003",
  "error_msg": "Arguments of path can not be null."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
