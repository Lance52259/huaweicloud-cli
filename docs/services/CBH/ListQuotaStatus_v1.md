# ListQuotaStatus

获取当前租户所选择的可用分区、性能规格所对应的弹性云服务器是否可用。

- 云服务：CBH（CBH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cbs/instance/ecs-quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    string    query    创建云堡垒机所在的可用区，需要指定可用分区名称。
    可参考[地区和终端节点](https://developer.huaweicloud.com/endpoint)获取
  --resource_spec_code
    required    string    query    待创建云堡垒机规格ID，例如：
    - cbh.basic.10  10资产标准版
    - cbh.enhance.10  10资产专业版
    已上线的规格详情请参见《云堡垒机常见问题》的购买，[云堡垒机实例有哪些规格](https://support.huaweicloud.com/cbh_faq/cbh_03_0025.html)章节。
```

## 请求示例

```bash
hcloud CBH ListQuotaStatus/v1 --cli-profile=profileName --project_id=value --availability_zone=value --resource_spec_code=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status_v6
    string    支持IPv6弹性云服务器资源状态。
    - sellout 售罄
    - normal  正常商用
    - abandon 下线（即不显示）
  status
    string    弹性云服务器资源状态。
    - sellout 售罄
    - normal  正常商用
    - abandon 下线（即不显示）
  eip_quota
    integer    弹性配额信息，返回默认值null。
  quota
    integer    剩余可创建云堡垒机配额信息，返回默认值null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "normal",
  "status_v6": "sellout"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
