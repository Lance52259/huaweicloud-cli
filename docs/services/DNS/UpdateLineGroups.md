# UpdateLineGroups

修改线路分组。该接口部分区域未上线，如需使用请提交工单申请开通。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`PUT /v2.1/linegroups/{{linegroup_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --linegroup_id
    required    string    path    线路分组ID。
  --lines.[N]
    required    array<string>    body    线路列表。
  --name
    required    string    body    线路分组名称。
    不能与自定义线路名称、预制线路名称重复。
    取值范围：1-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）。
  --description
    optional    string    body    线路分组的描述信息。长度不超过255个字符。默认值为空。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DNS UpdateLineGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS UpdateLineGroups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "lines": [
      {}
    ],
    "name": "string"
  },
  "path": {
    "linegroup_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DNS UpdateLineGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  name
    string    线路分组名称。
  lines.[N]
    array<string>    线路分组包含的线路列表。
    解析线路ID。
  status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ERROR：失败
  description
    string    线路分组的描述信息
  line_id
    string    线路分组的ID。
  created_at
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  updated_at
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "created_at": "2019-07-29T08:41:38.096",
  "description": "456",
  "line_id": "lgroup_ff8080826c33046a016c3ce46a3322cf",
  "lines": [
    "ST",
    "LA"
  ],
  "name": "linegroup",
  "status": "PENDING_UPDATE",
  "updated_at": "2019-07-29T09:19:40.364"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
