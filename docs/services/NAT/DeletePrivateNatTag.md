# DeletePrivateNatTag

- 幂等接口：
- 删除时，不对标签字符集做校验，调用接口前必须要做encodeURI，服务端需要对接口uri做decodeURI。删除的key不存在报404，key不能为空或者空字符串。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`DELETE /v3/{{project_id}}/private-nat-gateways/{{resource_id}}/tags/{{key}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key
    required    string    path    标签key。
  --resource_id
    required    string    path    私网NAT网关的ID。
```

## 请求示例

```bash
hcloud NAT DeletePrivateNatTag --cli-profile=profileName --project_id=value --key=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
