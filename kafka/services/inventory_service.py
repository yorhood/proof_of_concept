import json, os
from datetime import datetime, timezone
from confluent_kafka import Consumer, Producer

BOOTSTRAP = os.environ['BOOTSTRAP']
stock = {'item1': 100, 'item2': 50, 'item3': 75, 'item4': 25}
reservations = {}

consumer = Consumer({'bootstrap.servers': BOOTSTRAP, 'group.id': 'inventory-group',
                     'auto.offset.reset': 'earliest', 'enable.auto.commit': False})
producer = Producer({'bootstrap.servers': BOOTSTRAP, 'acks': 'all',
                     'enable.idempotence': True})
consumer.subscribe(['orders', 'payments'])

def emit(order_id, event_type, **fields):
    event = {'event_type': event_type, 'order_id': order_id,
             'timestamp': datetime.now(timezone.utc).isoformat(), **fields}
    producer.produce('inventory-events', key=order_id, value=json.dumps(event))
    producer.flush()
    print(event_type, order_id, fields, flush=True)

print('stock initial:', stock, flush=True)
while True:
    msg = consumer.poll(1.0)
    if msg is None:
        continue
    if msg.error():
        print('erreur:', msg.error(), flush=True)
        continue
    event = json.loads(msg.value())
    order_id = event['order_id']
    if msg.topic() == 'orders' and order_id not in reservations:
        item, qty = event['item'], event['quantity']
        if stock[item] >= qty:
            stock[item] -= qty
            reservations[order_id] = (item, qty)
            emit(order_id, 'stock_reserved', item=item, quantity=qty, remaining=stock[item])
        else:
            emit(order_id, 'stock_rejected', item=item, requested=qty, available=stock[item])
    elif msg.topic() == 'payments' and event['event_type'] == 'payment_failed':
        reserved = reservations.pop(order_id, None)
        if reserved:
            stock[reserved[0]] += reserved[1]
            emit(order_id, 'stock_released', item=reserved[0], quantity=reserved[1],
                 remaining=stock[reserved[0]])
    consumer.commit(message=msg)