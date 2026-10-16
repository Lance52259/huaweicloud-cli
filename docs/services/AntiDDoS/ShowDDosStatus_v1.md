# ShowDDosStatus

查询指定EIP的Anti-DDoS防护状态。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/antiddos/{{floating_ip_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --floating_ip_id
    required    string    path    用户EIP对应的ID
  --ip
    optional    string    query    用户EIP
```

## 请求示例

```bash
hcloud AntiDDoS ShowDDosStatus/v1 --cli-profile=profileName --project_id=value --floating_ip_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    防护状态，可选范围：
      - normal：表示正常
      - configging：表示设置中
      - notConfig：表示未设置
      - packetcleaning：表示清洗
      - packetdropping：表示黑洞
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "normal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
