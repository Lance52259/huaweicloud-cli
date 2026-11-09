# ListSupplyRecommendation

对ECS的资源供给的地域和规格进行推荐，推荐结果以打分的形式呈现，分数越高推荐程度越高

- 云服务：CMS（CMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/recommendations/ecs-supply`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户域ID
  --flavor_constraint.architecture_type.[N]
    optional    array<string>    body    接受的体系结构描述
  --flavor_constraint.flavor_requirements.[N].cpu_manufacturers.[N]
    optional    array<string>    body    可选CPU制造商，不填表示接受所有
  --flavor_constraint.flavor_requirements.[N].instance_generations.[N]
    optional    array<string>    body    接受的资源代系，不填表示接受所有
  --flavor_constraint.flavor_requirements.[N].memory_gb_per_vcpu.max
    optional    number    body    最大值，-1表示无限制
  --flavor_constraint.flavor_requirements.[N].memory_gb_per_vcpu.min
    optional    number    body    最小值，-1表示无限制
  --flavor_constraint.flavor_requirements.[N].memory_mb.max
    optional    integer    body    最大值，-1表示无限制
  --flavor_constraint.flavor_requirements.[N].memory_mb.min
    optional    integer    body    最小值，-1表示无限制
  --flavor_constraint.flavor_requirements.[N].vcpu_count.max
    optional    integer    body    最大值，-1表示无限制
  --flavor_constraint.flavor_requirements.[N].vcpu_count.min
    optional    integer    body    最小值，-1表示无限制
  --flavor_ids.[N]
    optional    array<string>    body    接受推荐的规格列表
  --limit
    optional    integer    body    查询返回的数量限制
  --locations.[N].availability_zone_id
    optional    string    body    可用区ID
  --locations.[N].region_id
    optional    string    body    区域ID
  --marker
    optional    string    body    取值为上一页数据的最后一条记录的唯一标记
  --option.enable_spot
    optional    boolean    body    是否推荐竞价实例
  --option.result_granularity
    optional    string    body    推荐结果的粒度
    BY_REGION：对每个区域打分，可使用多种规格满足需求
    BY_AZ：对每个可用区打分
    BY_FLAVOR：对每个规格打分，可使用多地域满足需求
    BY_FLAVOR_AND_REGION：对每个区域下的每个规格打分
    BY_FLAVOR_AND_AZ：对每个可用区下的每个规格打分
  --strategy
    optional    string    body    推荐的策略。
    CAPACITY：容量策略
    COST：成本策略
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CMS ListSupplyRecommendation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CMS ListSupplyRecommendation --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "flavor_constraint": {
      "architecture_type": [
        {}
      ],
      "flavor_requirements": [
        {
          "cpu_manufacturers": [
            {}
          ],
          "instance_generations": [
            {}
          ],
          "memory_gb_per_vcpu": {
            "max": 0,
            "min": 0
          },
          "memory_mb": {
            "max": 0,
            "min": 0
          },
          "vcpu_count": {
            "max": 0,
            "min": 0
          }
        }
      ]
    },
    "flavor_ids": [
      {}
    ],
    "limit": 0,
    "locations": [
      {
        "availability_zone_id": "string",
        "region_id": "string"
      }
    ],
    "marker": "string",
    "option": {
      "enable_spot": true,
      "result_granularity": "BY_REGION"
    },
    "strategy": "CAPACITY"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CMS ListSupplyRecommendation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  supply_recommendations.[N].flavor_id
    string    实例规格ID
  supply_recommendations.[N].region_id
    string    区域ID
  supply_recommendations.[N].availability_zone_id
    string    可用区ID
  supply_recommendations.[N].score
    integer    推荐分数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "supply_recommendations": [
    {
      "availability_zone_id": "az1",
      "flavor_id": "c6.large.2",
      "region_id": "region1",
      "score": 8
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
