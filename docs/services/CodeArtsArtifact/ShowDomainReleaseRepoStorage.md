# ShowDomainReleaseRepoStorage

查询租户发布库存储容量，包含已使用存储容量、最大存储容量、套餐类型和仓库数量等信息。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /devreposerver/v5/storage`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CodeArtsArtifact ShowDomainReleaseRepoStorage --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    请求成功或失败状态。
    **取值范围**：
    - success：请求成功。
    - error：请求失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.used_capacity
    string    **参数解释**:
    已使用存储量 ---带单位。
    **取值范围**:
    不涉及。
  result.total_capacity
    string    **参数解释**:
    租户存储最大量 ---带单位。
    **取值范围**:
    不涉及。
  result.used_capacity_size
    integer    **参数解释**:
    已使用存储量 ---字节。
    **取值范围**:
    不涉及。
  result.total_capacity_size
    integer    **参数解释**:
    租户存储最大量 ---字节。
    **取值范围**:
    不涉及。
  result.package_type
    string    **参数解释**:
    包周期套餐类型(0.no_package 1.basic 2.professional 3.platinum)。
    **取值范围**:
    不涉及。
  result.total_count
    integer    **参数解释**:
    项目仓库数量。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "package_type": "string",
    "total_capacity": "string",
    "total_capacity_size": 0,
    "total_count": 0,
    "used_capacity": "string",
    "used_capacity_size": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
