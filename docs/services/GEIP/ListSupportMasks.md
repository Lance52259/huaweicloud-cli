# ListSupportMasks

查询全域弹性公网IP段支持的掩码列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eip-segments/support-masks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
  --id
    optional    array    query    根据资源ID过滤
  --ip_version
    optional    array    query    根据IP版本过滤
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --mask
    optional    integer    query    根据掩码过滤
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --sort_dir
    optional    array    query    排序的方向，倒序或者正序
  --sort_key
    optional    array    query    按照sort_key指定的字段排序
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListSupportMasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListSupportMasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "mask": 1,
    "offset": 1,
    "page_reverse": true,
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListSupportMasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  support_masks.[N].id
    string    全域弹性公网IP段支持的掩码的ID
  support_masks.[N].ip_version
    integer    - 功能说明：全域弹性公网IP的版本
    - 取值范围：4、6
  support_masks.[N].mask
    integer    掩码长度
  support_masks.[N].created_at
    string    创建时间
  support_masks.[N].updated_at
    string    更新时间
  page_info.next_marker
    string    翻页时，作为后一页的marker取值
  page_info.previous_marker
    string    翻页时，作为前一页的marker取值
  page_info.current_count
    integer    当前页的数据总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "13d076eb-925f-49d5-a95a-8cbb4a27b736"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a",
  "support_masks": [
    {
      "created_at": "2023-08-08T02:01:28Z",
      "id": "13d076eb-925f-49d5-a95a-8cbb4a27b736",
      "ip_version": 4,
      "mask": 26,
      "updated_at": "2023-08-08T02:01:28Z"
    },
    {
      "created_at": "2023-08-10T03:31:30Z",
      "id": "816b91a8-076e-4a21-b3b7-473cda4c77e9",
      "ip_version": 6,
      "mask": 126,
      "updated_at": "2023-08-10T03:31:30Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
