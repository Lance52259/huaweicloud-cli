# ShowOrderStatus

查询活动时间租户开通情况

- 云服务：AstroZero（AstroZero）
- 接口版本：v1
- 请求方式：`POST /rest/astro-zero/v1.0/service/queryTenant`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    body    租户id
  --end_time
    required    string    body    活动结束时间,必填
  --start_time
    required    string    body    活动开始时间,必填
```

## 请求示例

```bash
hcloud AstroZero ShowOrderStatus --cli-profile=profileName --domain_id=value --end_time=value --start_time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resCode
    string    响应码
  resMsg
    string    响应信息
  result
    object    -
  result.order
    boolean    活动时间内是否订购,false:未订购，true:订购
  result.type
    integer    订购类型，0:免费版，1:付费版
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resCode": "0",
  "resMsg": "success",
  "result": {
    "order": false,
    "type": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
