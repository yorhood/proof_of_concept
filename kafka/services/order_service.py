import json, os, random, time, uuid
from datetime import datetime, timezone
from confluent_kafka import Producer

producer = Producer({'bootstrap.servers': os.environ['BOOTSTRAP'],
                     'acks': 'all', 'enable.idempotence': True})

while True:
    order_id = 'order-' + uuid.uuid4().hex[:8]
    event = {
        'event_type': 'order_created',
        'order_id': order_id,
        'user_id': 'user-%d' % random.randint(1, 100),
        'item': 'item%d' % random.randint(1, 4),
        'quantity': random.randint(1, 5),
        'amount': random.randint(10, 500),
        'timestamp': datetime.now(timezone.utc).isoformat(),
    }
    producer.produce('orders', key=order_id, value=json.dumps(event))
    producer.flush()
    print('order_created', order_id, event['item'], 'x%d' % event['quantity'], flush=True)
    time.sleep(5)

