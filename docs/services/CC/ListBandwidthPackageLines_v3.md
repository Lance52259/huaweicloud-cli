# ListBandwidthPackageLines

查询带宽包线路列表。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/bandwidth-packages/lines`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --level
    optional    string    query    根据带宽包等级进行查询。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --name
    optional    string    query    根据名称进行模糊查询。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListBandwidthPackageLines/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListBandwidthPackageLines/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "level": "value",
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListBandwidthPackageLines/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidth_package_lines.[N].local_region_id
    string    RegionID。
  bandwidth_package_lines.[N].remote_region_id
    string    RegionID。
  bandwidth_package_lines.[N].local_site_code
    string    站点编码。
  bandwidth_package_lines.[N].remote_site_code
    string    站点编码。
  bandwidth_package_lines.[N].support_levels.[N]
    array<string>    支持的等级列表。
  bandwidth_package_lines.[N].spec_codes.[N].level
    string    带宽包等级。
  bandwidth_package_lines.[N].spec_codes.[N].name_cn
    string    实例名称。
  bandwidth_package_lines.[N].spec_codes.[N].name_en
    string    实例名称。
  bandwidth_package_lines.[N].spec_codes.[N].spec_code
    string    带宽包实例的规格编码。
  bandwidth_package_lines.[N].spec_codes.[N].max_bandwidth
    integer    最大带宽。
  bandwidth_package_lines.[N].spec_codes.[N].min_bandwidth
    integer    最小带宽。
  bandwidth_package_lines.[N].spec_codes.[N].support_billing_modes.[N]
    array<integer>    带宽包实例在大陆站或国际站的计费方式。
    1：大陆站包周期。
    2：国际站包周期。
    3：大陆站按需计费。
    4：国际站按需计费。
    5：大陆站按95方式计费。
    6：国际站按95方式计费。
    7：大陆站按日95方式计费。
    8：国际站按日95方式计费。
  request_id
    string    请求ID。
  page_info.next_marker
    string    向后分页标识符。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    当前列表中资源数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth_package_lines": [],
  "page_info": {
    "current_count": 1
  },
  "request_id": "e3371202-7e85-4c16-bb4b-4e3c092734f7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
