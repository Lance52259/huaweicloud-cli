# UpdateGateWay

更新云储存网关。
- 允许更新云储存网关描述或场地信息。

- 云服务：CSG（CSG）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/gateway/{{gateway_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --gateway_id
    required    string    path    云储存网关ID
  --name
    optional    string    body    云储存网关名称
```

## 请求示例

```bash
hcloud CSG UpdateGateWay --cli-profile=profileName --project_id=value --gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "测试站点"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
