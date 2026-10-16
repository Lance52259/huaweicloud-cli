# ShowResourcesSummary

查询资源统计

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/resources-summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --end_time
    optional    string    query    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --provider
    optional    string    query    云服务类型,ecs,evs,sfsturbo,workspace,rds,gaussdb,cbr
  --region_id
    optional    string    query    区域ID
  --start_time
    optional    string    query    起始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
```

## 请求示例

1. 执行 `hcloud BCC ShowResourcesSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ShowResourcesSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "end_time": "value",
    "provider": "value",
    "region_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud BCC ShowResourcesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ep_id
    string    企业项目ID
  provider
    string    云服务类型
  region_id
    string    区域ID
  counts.[N].date
    string    日期, 如"2025-05-19"。
  counts.[N].total
    integer    资源总数
  counts.[N].unprotected.total
    integer    总数
  counts.[N].unprotected.ungraded
    integer    未定级资源总数
  counts.[N].unprotected.graded.total
    integer    总数
  counts.[N].unprotected.graded.complete_match
    integer    合规资源数
  counts.[N].unprotected.graded.partial_match
    integer    部分合规资源数
  counts.[N].unprotected.graded.no_match
    integer    不合规资源数
  counts.[N].protected.total
    integer    总数
  counts.[N].protected.ungraded
    integer    未定级资源总数
  counts.[N].protected.graded.total
    integer    总数
  counts.[N].protected.graded.complete_match
    integer    合规资源数
  counts.[N].protected.graded.partial_match
    integer    部分合规资源数
  counts.[N].protected.graded.no_match
    integer    不合规资源数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "date": "2025-09-09",
    "date_total": {
      "protected": {
        "graded": {
          "complete_match": 1,
          "no_match": 1,
          "partial_match": 1,
          "total": 1
        },
        "total": 1,
        "ungraded": 1
      },
      "total": 1,
      "unprotected": {
        "graded": {
          "complete_match": 1,
          "no_match": 1,
          "partial_match": 1,
          "total": 1
        },
        "total": 1,
        "ungraded": 1
      }
    },
    "regions": [
      {
        "providers": [
          {
            "count": {
              "protected": {
                "graded": {
                  "complete_match": 1,
                  "no_match": 1,
                  "partial_match": 1,
                  "total": 1
                },
                "total": 1,
                "ungraded": 1
              },
              "total": 1,
              "unprotected": {
                "graded": {
                  "complete_match": 1,
                  "no_match": 1,
                  "partial_match": 1,
                  "total": 1
                },
                "total": 1,
                "ungraded": 1
              }
            },
            "provider": "ecs"
          },
          {
            "count": {
              "protected": {
                "graded": {
                  "complete_match": 1,
                  "no_match": 1,
                  "partial_match": 1,
                  "total": 1
                },
                "total": 1,
                "ungraded": 1
              },
              "total": 1,
              "unprotected": {
                "graded": {
                  "complete_match": 1,
                  "no_match": 1,
                  "partial_match": 1,
                  "total": 1
                },
                "total": 1,
                "ungraded": 1
              }
            },
            "provider": "evs"
          }
        ],
        "region_id": "cn-north-7",
        "region_total": {
          "protected": {
            "graded": {
              "complete_match": 1,
              "no_match": 1,
              "partial_match": 1,
              "total": 1
            },
            "total": 1,
            "ungraded": 1
          },
          "total": 1,
          "unprotected": {
            "graded": {
              "complete_match": 1,
              "no_match": 1,
              "partial_match": 1,
              "total": 1
            },
            "total": 1,
            "ungraded": 1
          }
        }
      }
    ]
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
