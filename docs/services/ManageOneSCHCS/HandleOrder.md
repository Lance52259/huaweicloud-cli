# HandleOrder

对订单进行操作。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{json}'  https://accessip:port/rest/order/v3.0/orders/20231123062606119246823/action
```
'订单操作接口'


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/order/v3.0/orders/{{order_id}}/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --order_id
    required    string    path    订单id，最大长度36。
  --action
    required    string    body    订单操作类型,modify 修改(与创建订单的请求体一致)、recall 撤回、close 关闭、retry 失败重试、submitExecute 提交实施、submitApproval 提交审批、remind 催办、forceClose 强制关闭
```

## 请求示例

```bash
hcloud ManageOneSCHCS HandleOrder --cli-profile=profileName --order_id=value --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
