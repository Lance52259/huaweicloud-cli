# UninstallCbhEip

云堡垒机实例解绑弹性公网IP。

- 云服务：CBH（CBH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cbs/instance/{{server_id}}/eip/unbind`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云堡垒机实例ID，使用UUID格式。
  --public_eip
    required    string    body    弹性公网IP，使用IP地址。
  --publicip_id
    required    string    body    弹性公网IP的ID,使用UUID格式。
```

## 请求示例

```bash
hcloud CBH UninstallCbhEip/v1 --cli-profile=profileName --project_id=value --server_id=value --public_eip=value --publicip_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
