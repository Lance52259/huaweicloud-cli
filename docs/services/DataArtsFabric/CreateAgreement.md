# CreateAgreement

注册租户协议

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/agreement`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agreements.[N].agreement_name
    optional    string    body    协议名称。只能包含字母、数字、下划线和中划线，且长度为1到64个字符
  --agreements.[N].agreement_version
    optional    string    body    协议版本号。只能包含字母和数字，且长度为1到32个字符
```

## 请求示例

```bash
hcloud DataArtsFabric CreateAgreement --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
