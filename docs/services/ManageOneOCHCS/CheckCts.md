# CheckCts

租户操作日志上报CTS的检查接口，供其他服务调用，需要验证token

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99%|
|可用性| Tier 2|
|数据一致性|最终一致,不一致时长<1 分钟|
|吞吐量|60 次/分钟|
|TP50请求时延|200 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/trace/v1/ctscheck`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud ManageOneOCHCS CheckCts --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
