# ValidateCssConnection

测试CSS集群连接

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/drug/css-clusters/connection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --css_id
    required    string    body    集群id
  --user_name
    required    string    body    集群用户账号
  --user_pwd
    required    string    body    集群用户密码，长度限制为[8,32]
```

## 请求示例

```bash
hcloud eiHealth ValidateCssConnection/v1 --cli-profile=profileName --project_id=value --css_id=value --user_name=value --user_pwd=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connected
    boolean    是否连通
  reason
    string    失败原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connected": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
