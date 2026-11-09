# CreateResJob

新建训练作业元数据，新建成功之后可手动执行此任务。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/workspaces/{{workspace_id}}/resources/{{resource_id}}/job-instance`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源id
  --workspace_id
    required    string    path    工作空间id
  --category
    required    string    body    类别：
    - RECALL，召回作业
    - DATASOURCE，数据源作业
    - FILTER，过滤作业
    - SORTING，排序作业
    - EVALUATE，效果评估作业
  --job_name
    required    string    body    作业名称，1-64位字母、数字、下划线、中划线组合
  --job_type
    required    string    body    作业类型：
    - WriteUserProfile，用户画像实时导入作业
    - WriteItemProfile，物品画像实时导入作业
    - UniversalProcess，行为数据实时导入作业
    - NearlineRecall，近线召回作业
    - EncodeProfile，近线特征工程作业
    - AttributeMatch，属性匹配召回作业
    - AlsCF，交替最小二乘协同过滤作业
    - BhvHistory，历史行为记忆召回作业
    - ItemCf，物品协同过滤召回作业
    - MenEdit，人工配置候选集作业
    - Ucb，UCB召回作业
    - UserCf，用户协同过滤召回作业
    - WeightBehavior，综合行为热度召回作业
    - Filter，历史行为过滤作业
    - AutoPreRank，智能ETL参数生成作业
    - ETL，离线特征工程作业
    - LR，LR作业
    - DEEPFM，DEEPFM作业
    - AutoGroup，AutoGroup作业
    - StreamRank，在线训练作业
    - DataStruct，识别数据结构作业
    - DataExploration，数据探索作业
    - DataImport，离线数据导入作业
    - Evaluate，效果评估作业
  --description
    optional    string    body    描述
  --exec_config.spark_calc_spec.driver_cores
    optional    integer    body    driver核数
  --exec_config.spark_calc_spec.driver_memory
    optional    string    body    driver内存
  --exec_config.spark_calc_spec.executor_cores
    optional    integer    body    executor核数
  --exec_config.spark_calc_spec.executor_memory
    optional    string    body    executor内存
  --exec_config.spark_calc_spec.num_executors
    optional    integer    body    executor个数
  --exec_config.spark_option_confs.[N].name
    optional    string    body    参数名称
  --exec_config.spark_option_confs.[N].value
    optional    string    body    参数值
  --job_config.algorithm_specify_parameters.active_function
    optional    string    body    激活函数(DEEPFM需要提供此参数,AutoGroup需要提供此参数)。
  --job_config.algorithm_specify_parameters.architecture.[N]
    optional    array<integer>    body    神经网络结构(DEEPFM需要提供此参数)。
  --job_config.algorithm_specify_parameters.embed_size.[N]
    optional    array<integer>    body    各阶隐向量长度(AutoGroup需要提供此参数)。
  --job_config.algorithm_specify_parameters.fix_structure
    optional    boolean    body    固定哈希结构(AutoGroup需要提供此参数)。
  --job_config.algorithm_specify_parameters.hash_compensation.[N]
    optional    array<number>    body    特征交互层惩罚项系数(AutoGroup需要提供此参数)。
  --job_config.algorithm_specify_parameters.hash_sizes.[N]
    optional    array<integer>    body    哈希长度(AutoGroup需要提供此参数)。
  --job_config.algorithm_specify_parameters.latent_vector_length
    optional    integer    body    隐向量长度(DEEPFM需要提供此参数)。
  --job_config.algorithm_specify_parameters.max_order
    optional    integer    body    最大交互阶数(AutoGroup需要提供此参数)。
  --job_config.algorithm_specify_parameters.merge_multi_hot
    optional    boolean    body    融合多值特征(AutoGroup需要提供此参数)。
  --job_config.algorithm_specify_parameters.mlp_architecture.[N]
    optional    array<integer>    body    神经网络结构(AutoGroup需要提供此参数)。
  --job_config.algorithm_specify_parameters.structure_optimizer.decay_rate
    optional    number    body    衰减因子。
  --job_config.algorithm_specify_parameters.structure_optimizer.decay_steps
    optional    number    body    衰减步长。
  --job_config.algorithm_specify_parameters.structure_optimizer.epsilon
    optional    number    body    数值稳定常量。
  --job_config.algorithm_specify_parameters.structure_optimizer.initial_accumulator_value
    optional    number    body    初始梯度累加和。
  --job_config.algorithm_specify_parameters.structure_optimizer.lambda1
    optional    number    body    L1正则项系数。
  --job_config.algorithm_specify_parameters.structure_optimizer.lambda2
    optional    number    body    L2正则项系数。
  --job_config.algorithm_specify_parameters.structure_optimizer.learning_rate
    optional    number    body    学习率。
  --job_config.algorithm_specify_parameters.structure_optimizer.type
    optional    string    body    优化器类型。
  --job_config.algorithm_specify_parameters.use_wide_part
    optional    boolean    body    使用线性部分(AutoGroup需要提供此参数)。
  --job_config.algorithm_specify_parameters.value_keep_probability
    optional    number    body    神经元值保留概率(DEEPFM需要提供此参数,AutoGroup需要提供此参数)。
  --job_config.behavior_frequencys.[N].behavior_type
    optional    string    body    行为类型：
    - view，曝光
    - click，点击
    - collect，收藏
    - uncollect，取消收藏
    - search_click，搜索后点击
    - comment，评论
    - share，分享
    - like，点赞
    - dislike，点衰
    - grade，评分
    - consume，消费
    - use，观看视频/听音乐/阅读
    - download，下载
    - tip，打赏
    - subscribe，关注
  --job_config.behavior_frequencys.[N].lower_limit
    optional    integer    body    最小次数。
  --job_config.behavior_frequencys.[N].time_interval
    optional    integer    body    时间区间。
  --job_config.behavior_frequencys.[N].upper_limit
    optional    integer    body    最大次数。
  --job_config.behavior_gravity.algo_type
    optional    string    body    算法类型:
    - normal，通用
    - time，时间
  --job_config.behavior_gravity.view_type
    optional    string    body    行为次数统计方法：
    - pv，访问量
    - uv，独立访客
  --job_config.behavior_gravity.weaken_factor
    optional    number    body    衰减因子。
  --job_config.behavior_logic
    optional    string    body    行为逻辑过滤（历史行为过滤作业需提供此参数）：
    - AND，同时满足则过滤
    - OR， 满足一个则过滤
  --job_config.category.item_meta_list.[N]
    optional    array<string>    body    物品特征。
  --job_config.category.user_meta_list.[N]
    optional    array<string>    body    用户特征。
  --job_config.deep_learning_parameters.batch_size
    optional    integer    body    批量大小。
  --job_config.deep_learning_parameters.dataset_split_parts
    optional    integer    body    训练数据集切分数量。
  --job_config.deep_learning_parameters.early_stop_iterations
    optional    integer    body    提前终止训练轮数。
  --job_config.deep_learning_parameters.initial_parameters.initial_method
    optional    string    body    初始化方法。
  --job_config.deep_learning_parameters.initial_parameters.max_value
    optional    number    body    最大值。
  --job_config.deep_learning_parameters.initial_parameters.mean_value
    optional    number    body    平均值。
  --job_config.deep_learning_parameters.initial_parameters.min_value
    optional    number    body    最小值。
  --job_config.deep_learning_parameters.initial_parameters.standard_deviation
    optional    number    body    标准差。
  --job_config.deep_learning_parameters.max_iterations
    optional    integer    body    最大迭代轮数。
  --job_config.deep_learning_parameters.optimize_parameters.decay_rate
    optional    number    body    衰减因子。
  --job_config.deep_learning_parameters.optimize_parameters.decay_steps
    optional    number    body    衰减步长。
  --job_config.deep_learning_parameters.optimize_parameters.epsilon
    optional    number    body    数值稳定常量。
  --job_config.deep_learning_parameters.optimize_parameters.initial_accumulator_value
    optional    number    body    初始梯度累加和。
  --job_config.deep_learning_parameters.optimize_parameters.lambda1
    optional    number    body    L1正则项系数。
  --job_config.deep_learning_parameters.optimize_parameters.lambda2
    optional    number    body    L2正则项系数。
  --job_config.deep_learning_parameters.optimize_parameters.learning_rate
    optional    number    body    学习率。
  --job_config.deep_learning_parameters.optimize_parameters.type
    optional    string    body    优化器类型。
  --job_config.deep_learning_parameters.regular_parameters.embed_l2_regularization
    optional    number    body    隐向量层L2正则化系数。
  --job_config.deep_learning_parameters.regular_parameters.l2_regularization
    optional    number    body    L2正则项系数。
  --job_config.deep_learning_parameters.regular_parameters.regular_loss_compute_mode
    optional    string    body    正则损失计算方式。
  --job_config.deep_learning_parameters.regular_parameters.structure_l2_regularization
    optional    number    body    结构化部分L2正则化系数。
  --job_config.deep_learning_parameters.regular_parameters.wide_l2_regularization
    optional    number    body    wide部分L2正则化系数。
  --job_config.deep_learning_parameters.restart_train
    optional    boolean    body    重新训练。
  --job_config.features_engineering.item_features.[N].attr.data_type
    optional    string    body    数据类型。
  --job_config.features_engineering.item_features.[N].attr.name
    optional    string    body    名称。
  --job_config.features_engineering.item_features.[N].attr.other_uses.[N]
    optional    array<string>    body    其他用途。
  --job_config.features_engineering.item_features.[N].discrete_method
    optional    string    body    离散方法：
    - equal_distance_discrete，等距离散
    - user_define_discrete，自定义离散
    - normalize，归一化
    - null，不离散
  --job_config.features_engineering.item_features.[N].params
    optional    object    body    具体处理参数。
  --job_config.features_engineering.rank_etl_filter.filter_type
    optional    string    body    行为去重方式：
    - abs_weight，权重绝对值
    - date，日期
  --job_config.features_engineering.rank_etl_filter.is_monday_first
    optional    boolean    body    周一是否是第一天。
  --job_config.features_engineering.rank_etl_filter.time_type
    optional    string    body    时间类型：
    - day，天
    - week，周
    - month，月
  --job_config.features_engineering.user_features.[N].attr.data_type
    optional    string    body    数据类型。
  --job_config.features_engineering.user_features.[N].attr.name
    optional    string    body    名称。
  --job_config.features_engineering.user_features.[N].attr.other_uses.[N]
    optional    array<string>    body    其他用途。
  --job_config.features_engineering.user_features.[N].discrete_method
    optional    string    body    离散方法：
    - equal_distance_discrete，等距离散
    - user_define_discrete，自定义离散
    - normalize，归一化
    - null，不离散
  --job_config.features_engineering.user_features.[N].params
    optional    object    body    具体处理参数。
  --job_config.file_path
    optional    string    body    文件路径（人工配置候选集作业需要提供此参数）。
  --job_config.flows.attr_pair_rules_filter.[N].attr_pairs.[N].party_a
    optional    string    body    被推荐对象的属性名。
  --job_config.flows.attr_pair_rules_filter.[N].attr_pairs.[N].party_b
    optional    string    body    被推荐对象的属性名。
  --job_config.flows.attr_pair_rules_reserve.[N].attr_pairs.[N].party_a
    optional    string    body    被推荐对象的属性名。
  --job_config.flows.attr_pair_rules_reserve.[N].attr_pairs.[N].party_b
    optional    string    body    被推荐对象的属性名。
  --job_config.flows.attr_value_rules_filter.[N].attr_values_a.[N].name
    optional    string    body    属性名称。
  --job_config.flows.attr_value_rules_filter.[N].attr_values_a.[N].value
    optional    string    body    属性值。
  --job_config.flows.attr_value_rules_filter.[N].attr_values_b.[N].name
    optional    string    body    属性名称。
  --job_config.flows.attr_value_rules_filter.[N].attr_values_b.[N].value
    optional    string    body    属性值。
  --job_config.flows.attr_value_rules_reserve.[N].attr_values_a.[N].name
    optional    string    body    属性名称。
  --job_config.flows.attr_value_rules_reserve.[N].attr_values_a.[N].value
    optional    string    body    属性值。
  --job_config.flows.attr_value_rules_reserve.[N].attr_values_b.[N].name
    optional    string    body    属性名称。
  --job_config.flows.attr_value_rules_reserve.[N].attr_values_b.[N].value
    optional    string    body    属性值。
  --job_config.flows.attribute_info.num_statistics_type
    optional    string    body    统计方式：
    - ORDER，顺序
    - ABS，绝对值
  --job_config.flows.attribute_info.numerical_attrs.[N].name
    optional    string    body    特征名。
  --job_config.flows.attribute_info.numerical_attrs.[N].weight
    optional    number    body    权重。
  --job_config.flows.attribute_info.rank_feature_pairs.[N].feature_name_a
    optional    string    body    待推荐对象的属性。
  --job_config.flows.attribute_info.rank_feature_pairs.[N].feature_name_b
    optional    string    body    被推荐对象的属性。
  --job_config.flows.attribute_info.rank_feature_pairs.[N].weight
    optional    number    body    权重。
  --job_config.flows.bloom_filter_conf.behaviors.[N]
    optional    array<string>    body    待过滤行为类型。
  --job_config.flows.bloom_filter_conf.interval
    optional    integer    body    过滤时间。
  --job_config.flows.ctr_job
    optional    string    body    排序作业（使用点击率预估时需要提供此参数）。
  --job_config.flows.deduplication_list.[N].attributes.[N]
    optional    array<string>    body    属性。
  --job_config.flows.filter_sets.[N]
    optional    array<string>    body    过滤配置信息。
  --job_config.flows.flow_id
    optional    string    body    流程id。
  --job_config.flows.group_attr
    optional    string    body    分组打散属性。
  --job_config.flows.pre_deal
    optional    boolean    body    在排序前去重。
  --job_config.flows.rank_setting
    optional    string    body    排序配置信息。
  --job_config.flows.ratio
    optional    integer    body    流量占比。
  --job_config.flows.rules.priority
    optional    integer    body    优先级。
  --job_config.flows.rules.rule_ratio
    optional    integer    body    规则占比。
  --job_config.flows.rules.table_name
    optional    string    body    候选集表名。
  --job_config.flows.toppings.[N]
    optional    array<string>    body    需要置顶的候选集列表。
  --job_config.indicators.[N].indicator_name
    optional    string    body    指标名称：
    - clickPVRate，点击PV率
    - clickUVRate，点击UV率
    - customize，自定义
  --job_config.indicators.[N].indicator_params.customize_formula.alias
    optional    string    body    别名。
  --job_config.indicators.[N].indicator_params.customize_formula.formula
    optional    string    body    公式。
  --job_config.indicators.[N].indicator_params.customize_parameter.alias
    optional    string    body    别名。
  --job_config.indicators.[N].indicator_params.customize_parameter.behavior_type
    optional    string    body    行为类型。
  --job_config.indicators.[N].indicator_params.customize_parameter.deduplication
    optional    string    body    去重。
  --job_config.indicators.[N].indicator_params.customize_parameter.threshold
    optional    number    body    阈值。
  --job_config.load_profile
    optional    boolean    body    导入画像（离线数据导入作业需要提供此参数）。
  --job_config.load_widetable
    optional    boolean    body    导入宽表（离线数据导入作业需要提供此参数）。
  --job_config.match_feature_pairs.[N].item_feature_name
    optional    string    body    物品特征。
  --job_config.match_feature_pairs.[N].match_count
    optional    boolean    body    匹配个数度量。
  --job_config.match_feature_pairs.[N].user_feature_name
    optional    string    body    用户特征。
  --job_config.match_feature_pairs.[N].weight
    optional    number    body    权重。
  --job_config.match_type
    optional    string    body    匹配类型（属性匹配召回作业需提供此参数）：
    - UI，基于用户推荐物品
    - UU，基于用户推荐用户
    - II，基于物品推荐物品
    - IU，基于物品推荐用户
  --job_config.matrix_factorization.implicit_vector_rank
    optional    integer    body    隐向量维度。
  --job_config.matrix_factorization.max_iterator_num
    optional    integer    body    迭代次数。
  --job_config.matrix_factorization.regular_param
    optional    number    body    优化正则化系数。
  --job_config.max_recommended_num
    optional    integer    body    最大候选集个数（所有召回作业需提供此参数）。
  --job_config.nearline_recall_param.itemCF_job_name
    optional    string    body    物品协同过滤作业名称。
  --job_config.nearline_recall_param.recall_fileds.[N].name
    optional    string    body    字段名称。
  --job_config.nearline_recall_param.recall_fileds.[N].value
    optional    integer    body    使用字段值的个数。
  --job_config.nearline_recall_param.retainDays
    optional    integer    body    保留期(天)。
  --job_config.nearline_recall_param.timeFeature
    optional    string    body    时间特征。
  --job_config.nearline_recall_param.time_limit
    optional    boolean    body    时间过滤。
  --job_config.offline_rank_job_name
    optional    string    body    离线排序作业名称（在线训练任务需要提供此参数）。
  --job_config.optimizer.decay_rate
    optional    number    body    衰减因子。
  --job_config.optimizer.decay_steps
    optional    number    body    衰减步长。
  --job_config.optimizer.epsilon
    optional    number    body    数值稳定常量。
  --job_config.optimizer.initial_accumulator_value
    optional    number    body    初始梯度累加和。
  --job_config.optimizer.lambda1
    optional    number    body    L1正则项系数。
  --job_config.optimizer.lambda2
    optional    number    body    L2正则项系数。
  --job_config.optimizer.learning_rate
    optional    number    body    学习率。
  --job_config.optimizer.type
    optional    string    body    优化器类型。
  --job_config.sample_param.divide_type
    optional    string    body    训练集测试集划分方式：
    - TIME，时间比例
    - RAMDOM，个数比例
  --job_config.sample_param.test_rate
    optional    number    body    测试数据占比。
  --job_config.sample_param.train_rate
    optional    number    body    训练数据占比。
  --job_config.save_mode
    optional    string    body    保留已有宽表（离线数据导入作业需要提供此参数）：
    - append，是
    - new，否
    - overwirte，覆盖
  --job_config.striping.band
    optional    integer    body    相似程度。
  --job_config.striping.nearest_neighborhood
    optional    integer    body    最近领域个数。
  --job_config.striping.row
    optional    integer    body    相似距离。
  --job_config.ucb_param.alpha
    optional    number    body    折中参数。
  --job_config.ucb_param.min_used_num
    optional    integer    body    最小行为次数。
  --job_config.update_interval
    optional    integer    body    更新周期（在线训练任务需要提供此参数）。
  --schedule
    optional    string    body    调度参数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RES CreateResJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RES CreateResJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "category": "string",
    "description": "string",
    "exec_config": {
      "spark_calc_spec": {
        "driver_cores": 0,
        "driver_memory": "string",
        "executor_cores": 0,
        "executor_memory": "string",
        "num_executors": 0
      },
      "spark_option_confs": [
        {
          "name": "string",
          "value": "string"
        }
      ]
    },
    "job_config": {
      "algorithm_specify_parameters": {
        "active_function": "relu",
        "architecture": [
          {}
        ],
        "embed_size": [
          {}
        ],
        "fix_structure": true,
        "hash_compensation": [
          {}
        ],
        "hash_sizes": [
          {}
        ],
        "latent_vector_length": 0,
        "max_order": 0,
        "merge_multi_hot": true,
        "mlp_architecture": [
          {}
        ],
        "structure_optimizer": {
          "decay_rate": 0,
          "decay_steps": 0,
          "epsilon": 0,
          "initial_accumulator_value": 0,
          "lambda1": 0,
          "lambda2": 0,
          "learning_rate": 0,
          "type": "adam"
        },
        "use_wide_part": true,
        "value_keep_probability": 0
      },
      "behavior_frequencys": [
        {
          "behavior_type": "string",
          "lower_limit": 0,
          "time_interval": 0,
          "upper_limit": 0
        }
      ],
      "behavior_gravity": {
        "algo_type": "string",
        "view_type": "string",
        "weaken_factor": 0
      },
      "behavior_logic": "string",
      "category": {
        "item_meta_list": [
          {}
        ],
        "user_meta_list": [
          {}
        ]
      },
      "deep_learning_parameters": {
        "batch_size": 0,
        "dataset_split_parts": 0,
        "early_stop_iterations": 0,
        "initial_parameters": {
          "initial_method": "normal",
          "max_value": 0,
          "mean_value": 0,
          "min_value": 0,
          "standard_deviation": 0
        },
        "max_iterations": 0,
        "optimize_parameters": {
          "decay_rate": 0,
          "decay_steps": 0,
          "epsilon": 0,
          "initial_accumulator_value": 0,
          "lambda1": 0,
          "lambda2": 0,
          "learning_rate": 0,
          "type": "adam"
        },
        "regular_parameters": {
          "embed_l2_regularization": 0,
          "l2_regularization": 0,
          "regular_loss_compute_mode": "full",
          "structure_l2_regularization": 0,
          "wide_l2_regularization": 0
        },
        "restart_train": true
      },
      "features_engineering": {
        "item_features": [
          {
            "attr": {
              "data_type": "string",
              "name": "string",
              "other_uses": [
                {}
              ]
            },
            "discrete_method": "string",
            "params": {}
          }
        ],
        "rank_etl_filter": {
          "filter_type": "string",
          "is_monday_first": true,
          "time_type": "string"
        },
        "user_features": [
          {
            "attr": {
              "data_type": "string",
              "name": "string",
              "other_uses": [
                {}
              ]
            },
            "discrete_method": "string",
            "params": {}
          }
        ]
      },
      "file_path": "string",
      "flows": {
        "attr_pair_rules_filter": [
          {
            "attr_pairs": [
              {
                "party_a": "string",
                "party_b": "string"
              }
            ]
          }
        ],
        "attr_pair_rules_reserve": [
          {
            "attr_pairs": [
              {
                "party_a": "string",
                "party_b": "string"
              }
            ]
          }
        ],
        "attr_value_rules_filter": [
          {
            "attr_values_a": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "attr_values_b": [
              {
                "name": "string",
                "value": "string"
              }
            ]
          }
        ],
        "attr_value_rules_reserve": [
          {
            "attr_values_a": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "attr_values_b": [
              {
                "name": "string",
                "value": "string"
              }
            ]
          }
        ],
        "attribute_info": {
          "num_statistics_type": "ORDER",
          "numerical_attrs": [
            {
              "name": "string",
              "weight": 0
            }
          ],
          "rank_feature_pairs": [
            {
              "feature_name_a": "string",
              "feature_name_b": "string",
              "weight": 0
            }
          ]
        },
        "bloom_filter_conf": {
          "behaviors": [
            {}
          ],
          "interval": 0
        },
        "ctr_job": "string",
        "deduplication_list": [
          {
            "attributes": [
              {}
            ]
          }
        ],
        "filter_sets": [
          {}
        ],
        "flow_id": "string",
        "group_attr": "string",
        "pre_deal": true,
        "rank_setting": "string",
        "ratio": 0,
        "rules": {
          "priority": 0,
          "rule_ratio": 0,
          "table_name": "string"
        },
        "toppings": [
          {}
        ]
      },
      "indicators": [
        {
          "indicator_name": "string",
          "indicator_params": {
            "customize_formula": {
              "alias": "string",
              "formula": "string"
            },
            "customize_parameter": {
              "alias": "string",
              "behavior_type": "string",
              "deduplication": "string",
              "threshold": 0
            }
          }
        }
      ],
      "load_profile": true,
      "load_widetable": true,
      "match_feature_pairs": [
        {
          "item_feature_name": "string",
          "match_count": true,
          "user_feature_name": "string",
          "weight": 0
        }
      ],
      "match_type": "string",
      "matrix_factorization": {
        "implicit_vector_rank": 0,
        "max_iterator_num": 0,
        "regular_param": 0
      },
      "max_recommended_num": 0,
      "nearline_recall_param": {
        "itemCF_job_name": "string",
        "recall_fileds": [
          {
            "name": "string",
            "value": 0
          }
        ],
        "retainDays": 0,
        "timeFeature": "string",
        "time_limit": true
      },
      "offline_rank_job_name": "string",
      "optimizer": {
        "decay_rate": 0,
        "decay_steps": 0,
        "epsilon": 0,
        "initial_accumulator_value": 0,
        "lambda1": 0,
        "lambda2": 0,
        "learning_rate": 0,
        "type": "adam"
      },
      "sample_param": {
        "divide_type": "string",
        "test_rate": 0,
        "train_rate": 0
      },
      "save_mode": "string",
      "striping": {
        "band": 0,
        "nearest_neighborhood": 0,
        "row": 0
      },
      "ucb_param": {
        "alpha": 0,
        "min_used_num": 0
      },
      "update_interval": 0
    },
    "job_name": "string",
    "job_type": "string",
    "schedule": "string"
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RES CreateResJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功
  job.category
    string    类别。
  job.config_info
    string    配置信息。
  job.description
    string    描述。
  job.job_id
    string    作业id。
  job.job_name
    string    作业名称。
  job.job_type
    string    作业类型。
  job.next_schedule_time
    integer    下次调度时间。
  job.platform
    string    平台。
  job.resource_id
    string    资源id。
  job.schedule
    string    调度参数。
  job.status
    string    状态。
  job.workspace_id
    string    工作空间id。
  job.job_config.nearline_recall_param.time_limit
    boolean    时间过滤。
  job.job_config.nearline_recall_param.timeFeature
    string    时间特征。
  job.job_config.nearline_recall_param.retainDays
    integer    保留期(天)。
  job.job_config.nearline_recall_param.recall_fileds.[N].name
    string    字段名称。
  job.job_config.nearline_recall_param.recall_fileds.[N].value
    integer    使用字段值的个数。
  job.job_config.nearline_recall_param.itemCF_job_name
    string    物品协同过滤作业名称。
  job.job_config.max_recommended_num
    integer    最大候选集个数（所有召回作业需提供此参数）。
  job.job_config.match_feature_pairs.[N].user_feature_name
    string    用户特征。
  job.job_config.match_feature_pairs.[N].item_feature_name
    string    物品特征。
  job.job_config.match_feature_pairs.[N].weight
    number    权重。
  job.job_config.match_feature_pairs.[N].match_count
    boolean    匹配个数度量。
  job.job_config.striping.nearest_neighborhood
    integer    最近领域个数。
  job.job_config.striping.band
    integer    相似程度。
  job.job_config.striping.row
    integer    相似距离。
  job.job_config.match_type
    string    匹配类型（属性匹配召回作业需提供此参数）：
    - UI，基于用户推荐物品
    - UU，基于用户推荐用户
    - II，基于物品推荐物品
    - IU，基于物品推荐用户
  job.job_config.matrix_factorization.implicit_vector_rank
    integer    隐向量维度。
  job.job_config.matrix_factorization.regular_param
    number    优化正则化系数。
  job.job_config.matrix_factorization.max_iterator_num
    integer    迭代次数。
  job.job_config.behavior_frequencys.[N].behavior_type
    string    行为类型：
    - view，曝光
    - click，点击
    - collect，收藏
    - uncollect，取消收藏
    - search_click，搜索后点击
    - comment，评论
    - share，分享
    - like，点赞
    - dislike，点衰
    - grade，评分
    - consume，消费
    - use，观看视频/听音乐/阅读
    - download，下载
    - tip，打赏
    - subscribe，关注
  job.job_config.behavior_frequencys.[N].lower_limit
    integer    最小次数。
  job.job_config.behavior_frequencys.[N].upper_limit
    integer    最大次数。
  job.job_config.behavior_frequencys.[N].time_interval
    integer    时间区间。
  job.job_config.file_path
    string    文件路径（人工配置候选集作业需要提供此参数）。
  job.job_config.ucb_param.alpha
    number    折中参数。
  job.job_config.ucb_param.min_used_num
    integer    最小行为次数。
  job.job_config.behavior_gravity.weaken_factor
    number    衰减因子。
  job.job_config.behavior_gravity.view_type
    string    行为次数统计方法：
    - pv，访问量
    - uv，独立访客
  job.job_config.behavior_gravity.algo_type
    string    算法类型:
    - normal，通用
    - time，时间
  job.job_config.category.user_meta_list.[N]
    array<string>    用户特征。
  job.job_config.category.item_meta_list.[N]
    array<string>    物品特征。
  job.job_config.behavior_logic
    string    行为逻辑过滤（历史行为过滤作业需提供此参数）：
    - AND，同时满足则过滤
    - OR， 满足一个则过滤
  job.job_config.features_engineering.user_features.[N].attr.name
    string    名称。
  job.job_config.features_engineering.user_features.[N].attr.data_type
    string    数据类型。
  job.job_config.features_engineering.user_features.[N].attr.other_uses.[N]
    array<string>    其他用途。
  job.job_config.features_engineering.user_features.[N].discrete_method
    string    离散方法：
    - equal_distance_discrete，等距离散
    - user_define_discrete，自定义离散
    - normalize，归一化
    - null，不离散
  job.job_config.features_engineering.user_features.[N].params
    object    具体处理参数。
  job.job_config.features_engineering.item_features.[N].attr.name
    string    名称。
  job.job_config.features_engineering.item_features.[N].attr.data_type
    string    数据类型。
  job.job_config.features_engineering.item_features.[N].attr.other_uses.[N]
    array<string>    其他用途。
  job.job_config.features_engineering.item_features.[N].discrete_method
    string    离散方法：
    - equal_distance_discrete，等距离散
    - user_define_discrete，自定义离散
    - normalize，归一化
    - null，不离散
  job.job_config.features_engineering.item_features.[N].params
    object    具体处理参数。
  job.job_config.features_engineering.rank_etl_filter.filter_type
    string    行为去重方式：
    - abs_weight，权重绝对值
    - date，日期
  job.job_config.features_engineering.rank_etl_filter.time_type
    string    时间类型：
    - day，天
    - week，周
    - month，月
  job.job_config.features_engineering.rank_etl_filter.is_monday_first
    boolean    周一是否是第一天。
  job.job_config.sample_param.divide_type
    string    训练集测试集划分方式：
    - TIME，时间比例
    - RAMDOM，个数比例
  job.job_config.sample_param.train_rate
    number    训练数据占比。
  job.job_config.sample_param.test_rate
    number    测试数据占比。
  job.job_config.deep_learning_parameters.initial_parameters.initial_method
    string    初始化方法。
  job.job_config.deep_learning_parameters.initial_parameters.mean_value
    number    平均值。
  job.job_config.deep_learning_parameters.initial_parameters.standard_deviation
    number    标准差。
  job.job_config.deep_learning_parameters.initial_parameters.min_value
    number    最小值。
  job.job_config.deep_learning_parameters.initial_parameters.max_value
    number    最大值。
  job.job_config.deep_learning_parameters.optimize_parameters.type
    string    优化器类型。
  job.job_config.deep_learning_parameters.optimize_parameters.learning_rate
    number    学习率。
  job.job_config.deep_learning_parameters.optimize_parameters.initial_accumulator_value
    number    初始梯度累加和。
  job.job_config.deep_learning_parameters.optimize_parameters.lambda1
    number    L1正则项系数。
  job.job_config.deep_learning_parameters.optimize_parameters.lambda2
    number    L2正则项系数。
  job.job_config.deep_learning_parameters.optimize_parameters.epsilon
    number    数值稳定常量。
  job.job_config.deep_learning_parameters.optimize_parameters.decay_rate
    number    衰减因子。
  job.job_config.deep_learning_parameters.optimize_parameters.decay_steps
    number    衰减步长。
  job.job_config.deep_learning_parameters.regular_parameters.l2_regularization
    number    L2正则项系数。
  job.job_config.deep_learning_parameters.regular_parameters.regular_loss_compute_mode
    string    正则损失计算方式。
  job.job_config.deep_learning_parameters.regular_parameters.embed_l2_regularization
    number    隐向量层L2正则化系数。
  job.job_config.deep_learning_parameters.regular_parameters.wide_l2_regularization
    number    wide部分L2正则化系数。
  job.job_config.deep_learning_parameters.regular_parameters.structure_l2_regularization
    number    结构化部分L2正则化系数。
  job.job_config.deep_learning_parameters.max_iterations
    integer    最大迭代轮数。
  job.job_config.deep_learning_parameters.early_stop_iterations
    integer    提前终止训练轮数。
  job.job_config.deep_learning_parameters.batch_size
    integer    批量大小。
  job.job_config.deep_learning_parameters.dataset_split_parts
    integer    训练数据集切分数量。
  job.job_config.deep_learning_parameters.restart_train
    boolean    重新训练。
  job.job_config.algorithm_specify_parameters.latent_vector_length
    integer    隐向量长度(DEEPFM需要提供此参数)。
  job.job_config.algorithm_specify_parameters.architecture.[N]
    array<integer>    神经网络结构(DEEPFM需要提供此参数)。
  job.job_config.algorithm_specify_parameters.active_function
    string    激活函数(DEEPFM需要提供此参数,AutoGroup需要提供此参数)。
  job.job_config.algorithm_specify_parameters.value_keep_probability
    number    神经元值保留概率(DEEPFM需要提供此参数,AutoGroup需要提供此参数)。
  job.job_config.algorithm_specify_parameters.embed_size.[N]
    array<integer>    各阶隐向量长度(AutoGroup需要提供此参数)。
  job.job_config.algorithm_specify_parameters.mlp_architecture.[N]
    array<integer>    神经网络结构(AutoGroup需要提供此参数)。
  job.job_config.algorithm_specify_parameters.max_order
    integer    最大交互阶数(AutoGroup需要提供此参数)。
  job.job_config.algorithm_specify_parameters.hash_sizes.[N]
    array<integer>    哈希长度(AutoGroup需要提供此参数)。
  job.job_config.algorithm_specify_parameters.hash_compensation.[N]
    array<number>    特征交互层惩罚项系数(AutoGroup需要提供此参数)。
  job.job_config.algorithm_specify_parameters.use_wide_part
    boolean    使用线性部分(AutoGroup需要提供此参数)。
  job.job_config.algorithm_specify_parameters.structure_optimizer.type
    string    优化器类型。
  job.job_config.algorithm_specify_parameters.structure_optimizer.learning_rate
    number    学习率。
  job.job_config.algorithm_specify_parameters.structure_optimizer.initial_accumulator_value
    number    初始梯度累加和。
  job.job_config.algorithm_specify_parameters.structure_optimizer.lambda1
    number    L1正则项系数。
  job.job_config.algorithm_specify_parameters.structure_optimizer.lambda2
    number    L2正则项系数。
  job.job_config.algorithm_specify_parameters.structure_optimizer.epsilon
    number    数值稳定常量。
  job.job_config.algorithm_specify_parameters.structure_optimizer.decay_rate
    number    衰减因子。
  job.job_config.algorithm_specify_parameters.structure_optimizer.decay_steps
    number    衰减步长。
  job.job_config.algorithm_specify_parameters.merge_multi_hot
    boolean    融合多值特征(AutoGroup需要提供此参数)。
  job.job_config.algorithm_specify_parameters.fix_structure
    boolean    固定哈希结构(AutoGroup需要提供此参数)。
  job.job_config.load_widetable
    boolean    导入宽表（离线数据导入作业需要提供此参数）。
  job.job_config.load_profile
    boolean    导入画像（离线数据导入作业需要提供此参数）。
  job.job_config.save_mode
    string    保留已有宽表（离线数据导入作业需要提供此参数）：
    - append，是
    - new，否
    - overwirte，覆盖
  job.job_config.indicators.[N].indicator_name
    string    指标名称：
    - clickPVRate，点击PV率
    - clickUVRate，点击UV率
    - customize，自定义
  job.job_config.indicators.[N].indicator_params.customize_parameter.alias
    string    别名。
  job.job_config.indicators.[N].indicator_params.customize_parameter.behavior_type
    string    行为类型。
  job.job_config.indicators.[N].indicator_params.customize_parameter.threshold
    number    阈值。
  job.job_config.indicators.[N].indicator_params.customize_parameter.deduplication
    string    去重。
  job.job_config.indicators.[N].indicator_params.customize_formula.alias
    string    别名。
  job.job_config.indicators.[N].indicator_params.customize_formula.formula
    string    公式。
  job.job_config.offline_rank_job_name
    string    离线排序作业名称（在线训练任务需要提供此参数）。
  job.job_config.update_interval
    integer    更新周期（在线训练任务需要提供此参数）。
  job.job_config.optimizer.type
    string    优化器类型。
  job.job_config.optimizer.learning_rate
    number    学习率。
  job.job_config.optimizer.initial_accumulator_value
    number    初始梯度累加和。
  job.job_config.optimizer.lambda1
    number    L1正则项系数。
  job.job_config.optimizer.lambda2
    number    L2正则项系数。
  job.job_config.optimizer.epsilon
    number    数值稳定常量。
  job.job_config.optimizer.decay_rate
    number    衰减因子。
  job.job_config.optimizer.decay_steps
    number    衰减步长。
  job.job_config.flows.flow_id
    string    流程id。
  job.job_config.flows.attr_pair_rules_filter.[N].attr_pairs.[N].party_a
    string    被推荐对象的属性名。
  job.job_config.flows.attr_pair_rules_filter.[N].attr_pairs.[N].party_b
    string    被推荐对象的属性名。
  job.job_config.flows.attr_pair_rules_reserve.[N].attr_pairs.[N].party_a
    string    被推荐对象的属性名。
  job.job_config.flows.attr_pair_rules_reserve.[N].attr_pairs.[N].party_b
    string    被推荐对象的属性名。
  job.job_config.flows.deduplication_list.[N].attributes.[N]
    array<string>    属性。
  job.job_config.flows.attribute_info.rank_feature_pairs.[N].feature_name_a
    string    待推荐对象的属性。
  job.job_config.flows.attribute_info.rank_feature_pairs.[N].feature_name_b
    string    被推荐对象的属性。
  job.job_config.flows.attribute_info.rank_feature_pairs.[N].weight
    number    权重。
  job.job_config.flows.attribute_info.numerical_attrs.[N].name
    string    特征名。
  job.job_config.flows.attribute_info.numerical_attrs.[N].weight
    number    权重。
  job.job_config.flows.attribute_info.num_statistics_type
    string    统计方式：
    - ORDER，顺序
    - ABS，绝对值
  job.job_config.flows.bloom_filter_conf.behaviors.[N]
    array<string>    待过滤行为类型。
  job.job_config.flows.bloom_filter_conf.interval
    integer    过滤时间。
  job.job_config.flows.group_attr
    string    分组打散属性。
  job.job_config.flows.pre_deal
    boolean    在排序前去重。
  job.job_config.flows.rank_setting
    string    排序配置信息。
  job.job_config.flows.rules.table_name
    string    候选集表名。
  job.job_config.flows.rules.rule_ratio
    integer    规则占比。
  job.job_config.flows.rules.priority
    integer    优先级。
  job.job_config.flows.filter_sets.[N]
    array<string>    过滤配置信息。
  job.job_config.flows.attr_value_rules_filter.[N].attr_values_a.[N].name
    string    属性名称。
  job.job_config.flows.attr_value_rules_filter.[N].attr_values_a.[N].value
    string    属性值。
  job.job_config.flows.attr_value_rules_filter.[N].attr_values_b.[N].name
    string    属性名称。
  job.job_config.flows.attr_value_rules_filter.[N].attr_values_b.[N].value
    string    属性值。
  job.job_config.flows.attr_value_rules_reserve.[N].attr_values_a.[N].name
    string    属性名称。
  job.job_config.flows.attr_value_rules_reserve.[N].attr_values_a.[N].value
    string    属性值。
  job.job_config.flows.attr_value_rules_reserve.[N].attr_values_b.[N].name
    string    属性名称。
  job.job_config.flows.attr_value_rules_reserve.[N].attr_values_b.[N].value
    string    属性值。
  job.job_config.flows.ctr_job
    string    排序作业（使用点击率预估时需要提供此参数）。
  job.job_config.flows.ratio
    integer    流量占比。
  job.job_config.flows.toppings.[N]
    array<string>    需要置顶的候选集列表。
  message
    string    返回消息（请求成功时，不返回此字段）
  error_code
    string    错误码（请求成功时，不返回此字段）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "job": {
    "category": "RECALL",
    "description": "",
    "job_id": "388af6ad73cb49dcaf058b929fe2ecbb",
    "job_name": "ae1",
    "job_type": "AlsCF",
    "next_schedule_time": 1588873800000,
    "platform": "OFFLINE",
    "resource_id": "286f3ab20331476b9c731ac32c97236f",
    "schedule": "00 50 01 * * ?",
    "status": "Draft",
    "workspace_id": "06a7c49afc00d4972ff1c0113d8c49ba"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
