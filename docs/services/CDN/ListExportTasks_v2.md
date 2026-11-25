# ListExportTasks

分页查询统计数据异步导出任务。
- 按修改时间降序排列
- 当任务状态为success时，返回参数中会包含下载链接（download_link）

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1/cdn/statistics/export-tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    **参数解释：**
    每页显示的条目数量
    **约束限制：**
    不涉及
    **取值范围：**
    0-100
    **默认取值：**
    10
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    > 表示从此偏移量开始查询
    
    **约束限制：**
    不涉及
    **取值范围：**
    offset大于等于0
    **默认取值：**
    0
  --task_id
    optional    string    query    **参数解释：**
    任务id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --task_name
    optional    string    query    **参数解释：**
    任务名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ListExportTasks/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ListExportTasks/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 10,
    "offset": 1,
    "task_id": "value",
    "task_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ListExportTasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    导出任务总数
    **取值范围：**
    不涉及
  data.[N].task_id
    string    **参数解释：**
    导出任务id
    **取值范围：**
    不涉及
  data.[N].task_name
    string    **参数解释：**
    导出任务名称
    **取值范围：**
    不涉及
  data.[N].status
    string    **参数解释：**
    任务状态
    **约束限制：**
    不涉及
    **取值范围：**
    - success: 成功
    - fail: 失败
    
    **默认取值：**
    不涉及
  data.[N].download_link
    string    **参数解释：**
    下载链接
    **取值范围：**
    不涉及
  data.[N].create_time
    integer    **参数解释：**
    创建时间
    **取值范围：**
    不涉及
  data.[N].update_time
    integer    **参数解释：**
    最近更新时间
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "create_time": 1675134803874,
      "download_link": "https://www.example.com/error.html",
      "status": "success",
      "task_id": "2459be350111d2da0f8dc010e0ac4c33",
      "task_name": "user-staticties",
      "update_time": 1675134803874
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
