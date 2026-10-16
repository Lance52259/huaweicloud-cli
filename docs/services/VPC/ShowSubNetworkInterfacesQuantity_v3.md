# ShowSubNetworkInterfacesQuantity

查询辅助弹性网卡数目

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/sub-network-interfaces/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud VPC ShowSubNetworkInterfacesQuantity/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  sub_network_interfaces
    integer    辅助弹性网卡数目
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "4a79f1f7-67eb-43be-a8be-eb57ba894f90",
  "sub_network_interfaces": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
