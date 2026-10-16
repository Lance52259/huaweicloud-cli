# ListExportTasks

分页查询统计数据异步导出任务。
- 按修改时间降序排列
- 当任务状态为success时，返回参数中会包含下载链接（download_link）

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1/cdn/statistics/export-tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CDN ListExportTasks/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ListExportTasks/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "task_id": "value",
    "task_name": "value"
  }
}
```

```bash
hcloud CDN ListExportTasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
### 错误响应示例（HTTP default）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
