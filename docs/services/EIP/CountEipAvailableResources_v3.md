# CountEipAvailableResources

IP池用于查询公网可用ip个数

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/eip/resources/available`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    body    查询的公共池数量
  --type
    optional    string    body    公共池类型
```

## 请求示例

```bash
hcloud EIP CountEipAvailableResources/v3 --cli-profile=profileName --project_id=value --limit=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    integer    - 功能说明：返回结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
