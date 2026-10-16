# ShowInstancePatchItems

分页获取节点补丁详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/patch/instance/compliant/{{instance_compliant_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_compliant_id
    required    string    path    合规性报告id
  --classification
    optional    string    query    分类
  --compliance_level
    optional    string    query    合规性级别
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    偏移量
  --patch_status
    optional    string    query    补丁状态
    INSTALLED：已安装
    INSTALLED_OTHER：已安装其他
    MISSING：缺失
    REJECT：拒绝
    FAILED：失败
    PENDING_REBOOT：已安装待重启
  --severity_level
    optional    string    query    严重性级别
  --sort_dir
    optional    string    query    排序
    - asc：升序
    - desc：降序
  --sort_key
    optional    string    query    排序字段
    -installed_time：补丁安装时间
  --title
    optional    string    query    补丁名称
```

## 请求示例

1. 执行 `hcloud COC ShowInstancePatchItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ShowInstancePatchItems --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_compliant_id": "value"
  },
  "query": {
    "classification": "value",
    "compliance_level": "value",
    "limit": 1,
    "offset": 1,
    "patch_status": "value",
    "severity_level": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "title": "value"
  }
}
```

```bash
hcloud COC ShowInstancePatchItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总条数
  compliance_items.[N].instance_id
    string    节点id
  compliance_items.[N].title
    string    补丁名称
  compliance_items.[N].classification
    string    分类
  compliance_items.[N].severity_level
    string    严重性级别
  compliance_items.[N].compliance_level
    string    合规性级别
  compliance_items.[N].patch_detail.installed_time
    integer    安装时间
  compliance_items.[N].patch_detail.patch_baseline_id
    string    补丁基线id
  compliance_items.[N].patch_detail.patch_baseline_name
    string    补丁基线名称
  compliance_items.[N].patch_detail.patch_status
    string    补丁状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compliance_items": [
    {
      "classification": "",
      "compliance_level": "UNSPECIFIED",
      "instance_id": "string",
      "patch_detail": {
        "installed_time": 1713864585000,
        "patch_baseline_id": "JX-f2d85e2554f7385cbbf2c23a01f41",
        "patch_baseline_name": "COC-EulerOSDefaultPatchBaseline",
        "patch_status": "PENDING_REBOOT"
      },
      "severity_level": "",
      "title": "string"
    }
  ],
  "count": 1
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
