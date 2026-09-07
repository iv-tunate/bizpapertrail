-- +goose Up
INSERT INTO
    subscription_plans (
        plan_name,
        duration_months,
        price,
        price_id,
        plan_code,
        sub_type
    )
VALUES
    (
        '1-Month Premium',
        1,
        3.78,
        'pi_placeholder1',
        'PLN_3edkilbsxrarq39',
        'premium'
    ),
    (
        '3-Months Premium',
        3,
        9.84,
        'pi_placeholder2',
        'PLN_drpe5jmgqrfpzqo',
        'premium'
    ),
    (
        '6-Months Premium',
        6,
        18.80,
        'pi_placeholder3',
        'PLN_u3as7sw139d5n7d',
        'premium'
    ),
    (
        '1-Year Premium',
        12,
        37.81,
        'pi_placeholder4',
        'PLN_0a6bcije0np8wl6',
        'premium'
    );