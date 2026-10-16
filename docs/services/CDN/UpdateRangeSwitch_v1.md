# UpdateRangeSwitch

Range回源是指源站在收到CDN节点回源请求时，根据http请求头中的Range信息返回指定范围的数据给CDN节点。

开启Range回源前需要确认源站是否支持Range请求，若源站不支持Range请求，开启Range回源将导致资源无法缓存。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`PUT /v1.0/cdn/domains/{{domain_id}}/range-switch`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    加速域名id。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --range_status
    required    string    body    range状态（"off"/"on"）
```

## 请求示例

```bash
hcloud CDN UpdateRangeSwitch/v1 --cli-profile=profileName --domain_id=value --range_status=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  origin_range.range_status
    string    range状态（"off"/"on"）
  origin_range.domain_id
    string    加速域名id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "origin_range": {
    "domain_id": "ff8080826812caa9016812dbfcd400ea",
    "range_status": "off"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
