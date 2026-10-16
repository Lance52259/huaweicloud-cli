# UpdateImageMember

用户收到共享镜像后，选择接受或者拒绝共享镜像。未接受的共享镜像无法使用。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/cloud-phone/images/{{image_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    镜像id。
  --status
    required    string    body    接受状态。  
    - accepted: 接受
    - rejected: 拒绝
```

## 请求示例

```bash
hcloud CPH UpdateImageMember --cli-profile=profileName --project_id=value --image_id=value --status=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "95f25ae6120643ac9e0effd633b37b98"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
