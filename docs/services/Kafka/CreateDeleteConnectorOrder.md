# CreateDeleteConnectorOrder

创建删除实例转储节点的订单。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/kafka/instances/{{instance_id}}/delete-connector-order`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --instance_id
    required    string    body    需要关闭connector的实例id，和请求路径上的一致。
  --url
    optional    string    body    提交关闭connector订单后前端跳转的页面
```

## 请求示例

```bash
hcloud Kafka CreateDeleteConnectorOrder --cli-profile=profileName --project_id=value --instance_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    返回cbc生成的订单id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2304180947HLABU"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
