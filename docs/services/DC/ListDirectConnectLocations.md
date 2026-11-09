# ListDirectConnectLocations

查询本区域下所有专线的接入点的信息，分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/direct-connect-locations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    array    query    根据资源ID过滤实例
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --name
    optional    array    query    根据名字过滤查询，可查询多个名字。
  --sort_dir
    optional    array    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
  --status
    optional    array    query    根椐资源状态过滤实例
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC ListDirectConnectLocations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListDirectConnectLocations --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "name": [
      "resourceA"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ],
    "status": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC ListDirectConnectLocations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  direct_connect_locations.[N].id
    string    专线接入站点资源的ID
  direct_connect_locations.[N].name
    string    专线接入点的名称
  direct_connect_locations.[N].region_id
    string    Location所属Region
  direct_connect_locations.[N].site_code
    string    专线接入点对应的站点编码
  direct_connect_locations.[N].address.en_us
    string    英文名称。
  direct_connect_locations.[N].address.zh_cn
    string    中文信息。
  direct_connect_locations.[N].locales.en_us
    string    区域英文名称。
  direct_connect_locations.[N].locales.zh_cn
    string    区域中文名称。
  direct_connect_locations.[N].provider_list.[N].id
    string    运营商id
  direct_connect_locations.[N].provider_list.[N].short_name
    string    运营商简写
  direct_connect_locations.[N].provider_list.[N].type
    string    运营商类型
  direct_connect_locations.[N].provider_list.[N].provider_value.en_us
    string    英文名称。
  direct_connect_locations.[N].provider_list.[N].provider_value.zh_cn
    string    中文信息。
  direct_connect_locations.[N].provider_list.[N].description
    string    运营商说明
  direct_connect_locations.[N].public_border_group
    string    专线接入点所属public_border_group
  direct_connect_locations.[N].latitude
    string    地理位置纬度
  direct_connect_locations.[N].longitude
    string    地理位置经度
  direct_connect_locations.[N].description
    string    描述信息。
  direct_connect_locations.[N].created_time
    string    创建时间。
  direct_connect_locations.[N].updated_time
    string    更新时间。
  direct_connect_locations.[N].available_port_speeds.[N]
    array<string>    接入点内设备可选的端口类型
  page_info.previous_marker
    string    上一页的marker，值为资源的uuid
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为资源的uuid，为空时表示最后一页
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "direct_connect_locations": [
    "string"
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "4ad3ef5a-5598-49ba-ab91-7c488cfe5723"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
