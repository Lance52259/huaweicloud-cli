# ListFunctionReservedInstances

获取函数预留实例数量。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/reservedinstances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    每次查询获取的最大函数记录数量
    
    最大值：400
    如果不提供该值或者提供的值大于400或等于0，则使用默认值：400
    如果该值小于0，则返回参数错误。
  --marker
    optional    string    query    上一次查询到的最后的记录位置。
  --urn
    optional    string    query    查询指定函数版本预留实例数的函数urn。
```

## 请求示例

```bash
hcloud FunctionGraph ListFunctionReservedInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  reservedinstances.[N].func_urn
    string    函数urn
  reservedinstances.[N].count
    integer    预留实例数目
  page_info.next_marker
    integer    下一次读取位置
  page_info.previous_marker
    integer    上一次读取位置
  page_info.current_count
    integer    当前页总数
  count
    integer    函数个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": 2,
    "previous_marker": 0
  },
  "reservedinstances": [
    {
      "count": 2,
      "func_urn": "urn:fss:xxxxx:46b6f338fc3445b8846c71dfb1fbxxxx:function:csharp:test2-0:latest"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
